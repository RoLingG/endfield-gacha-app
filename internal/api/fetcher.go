package api

import (
	"Go_Arknights_Gacha_App/internal/logger"
	"Go_Arknights_Gacha_App/internal/model"
	"Go_Arknights_Gacha_App/internal/retry"
	"Go_Arknights_Gacha_App/internal/storage"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"
)

const (
	// BaseUrlChar 为角色寻访记录分页查询接口地址。
	BaseUrlChar = "https://ef-webview.hypergryph.com/api/record/char"
	// BaseUrlCharMeta 为角色寻访卡池类型元数据接口地址。
	BaseUrlCharMeta = "https://ef-webview.hypergryph.com/api/record/char/meta"
	// BaseUrlWeapon 为武器寻访记录分页查询接口地址。
	BaseUrlWeapon = "https://ef-webview.hypergryph.com/api/record/weapon"
	// BaseUrlWeaponPool 为账号参与过的武器卡池列表接口地址。
	BaseUrlWeaponPool = "https://ef-webview.hypergryph.com/api/record/weapon/pool"
	// BaseUrlPoolContent 为卡池详情及 UP 物品配置查询接口地址。
	BaseUrlPoolContent = "https://ef-webview.hypergryph.com/api/content"
	// AppCodeEndfield 为终末地在鹰角账号绑定体系中的应用标识。
	AppCodeEndfield = "endfield"
	// AppCodeLogin 为鹰角 OAuth2 授权登录接口使用的应用标识。
	AppCodeLogin = "be36d44aa36bfb5b"
)

// ErrPoolNotFound 表示官方接口明确返回卡池不存在，用于死池清理判定；网络超时等临时错误不触发。
var ErrPoolNotFound = errors.New("pool not found")

// nonLimitedCharPools 记录不参与跨池保底继承的常驻/新手角色池，用于反向判定限定池。
// 限定池的 poolId 前缀由官方控制且可能持续新增（special / joint / rerun 均已出现），
// 因此通过排除非限定池来收集限定池 ID。
var nonLimitedCharPools = map[string]bool{
	"standard": true, // 基础寻访
	"beginner": true, // 启程寻访
}

// gachaSession 封装寻访记录接口请求所需的认证与区服上下文。
type gachaSession struct {
	Token    string
	ServerID string
	Lang     string
}

// get 发起带上下文的 HTTP GET 请求，并自动构造官方 WebView 接口校验所需的 Referer 头。
func (s *gachaSession) get(ctx context.Context, targetURL string, queryParams url.Values, refererPage string) ([]byte, error) {
	reqUrl := targetURL
	if len(queryParams) > 0 {
		reqUrl = targetURL + "?" + queryParams.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", reqUrl, nil)
	if err != nil {
		return nil, err
	}
	refParams := url.Values{}
	refParams.Set("u8_token", s.Token)
	refParams.Set("server", s.ServerID)
	refParams.Set("lang", s.Lang)
	req.Header.Set("Referer", fmt.Sprintf("https://ef-webview.hypergryph.com/page/%s?%s", refererPage, refParams.Encode()))
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP Status: %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// paginationRequest 封装一次通用分页抓取所需的会话、接口地址、增量早停集合与解析回调。
type paginationRequest[T model.GachaItem] struct {
	session     *gachaSession
	baseURL     string
	refererPage string
	knownSeqIDs map[string]struct{}
	buildParams func(seqID string) url.Values
	parseList   func(body []byte) (items []T, hasMore bool, nextSeqID string, err error)
}

// fetchPaginated 按 seq_id 游标循环抓取分页数据，直至 hasMore 为 false、命中增量早停或 ctx 取消。
// 每页请求内置指数退避重试，并在翻页间休眠 200ms 以避免触发限流。
func fetchPaginated[T model.GachaItem](ctx context.Context, req paginationRequest[T]) ([]T, error) {
	var list []T
	seqID := ""
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("操作被取消: %w", ctx.Err())
		default:
		}

		var raw json.RawMessage
		err := retry.DoWithContext(ctx, func() error {
			params := req.buildParams(seqID)
			body, err := req.session.get(ctx, req.baseURL, params, req.refererPage)
			if err != nil {
				return err
			}
			raw = body
			return nil
		}, retry.DefaultConfig)
		if err != nil {
			return nil, fmt.Errorf("获取数据失败: %v", err)
		}

		items, hasMore, next, err := req.parseList(raw)
		if err != nil {
			return nil, err
		}
		list = append(list, items...)
		// 增量早停：整页记录均已存在于 knownSeqIDs 时，后续页只会更旧，无需继续翻页
		if req.knownSeqIDs != nil && hasMore && len(items) > 0 {
			allKnown := true
			for _, item := range items {
				if _, ok := req.knownSeqIDs[item.GetSeqID()]; !ok {
					allKnown = false
					break
				}
			}
			if allKnown {
				break
			}
		}
		if !hasMore || len(items) == 0 {
			break
		}
		time.Sleep(200 * time.Millisecond) // 分页请求节流，避免高频翻页触发官方限流
		seqID = next
	}
	return list, nil
}

// FetchCharDataAll 并发抓取账号在所有角色卡池类型下的寻访记录，并将新发现的限定池 ID 持久化。
// knownSeqIDs 为本地已知记录的 SeqID 集合（只读，多个 goroutine 并发读安全），传入 nil 时执行全量抓取。
// 只要至少一个池类型抓取成功即返回聚合结果；token 为空、ctx 取消或全部池类型失败时返回错误。
func FetchCharDataAll(ctx context.Context, token, serverID, lang string, knownSeqIDs map[string]struct{}) ([]model.EndFieldCharInfo, error) {
	if token == "" {
		return nil, fmt.Errorf("token invalid")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	session := &gachaSession{Token: token, ServerID: serverID, Lang: lang}
	poolTypes := fetchCharPoolTypes(ctx, session)
	type result struct {
		data []model.EndFieldCharInfo
		err  error
	}
	results := make(chan result, len(poolTypes))
	for _, pt := range poolTypes {
		go func(poolType string) {
			data, err := fetchCharDataFromPool(ctx, session, poolType, knownSeqIDs)
			select {
			case results <- result{data: data, err: err}:
			case <-ctx.Done():
				return
			}
		}(pt)
	}
	var allData []model.EndFieldCharInfo
	successCount := 0
	for i := 0; i < len(poolTypes); i++ {
		select {
		case res := <-results:
			if res.err != nil {
				logger.Log.Warn("Failed to fetch pool", zap.Error(res.err))
				continue
			}
			allData = append(allData, res.data...)
			successCount++
		case <-ctx.Done():
			return nil, fmt.Errorf("操作被取消: %w", ctx.Err())
		}
	}
	if successCount == 0 {
		return nil, fmt.Errorf("未获取到任何角色数据")
	}

	poolIDSet := make(map[string]struct{})
	for _, item := range allData {
		if nonLimitedCharPools[item.PoolID] {
			continue
		}
		poolIDSet[item.PoolID] = struct{}{}
	}
	poolIDs := make([]string, 0, len(poolIDSet))
	for id := range poolIDSet {
		poolIDs = append(poolIDs, id)
	}
	if err := storage.SaveDiscoveredPoolIDs(poolIDs, false); err != nil {
		logger.Log.Error("Failed to save discovered char pool IDs", zap.Error(err))
	}

	return allData, nil
}

// fetchCharDataFromPool 按单个角色池类型分页抓取寻访记录。
func fetchCharDataFromPool(ctx context.Context, sess *gachaSession, poolType string, knownSeqIDs map[string]struct{}) ([]model.EndFieldCharInfo, error) {
	return fetchPaginated(ctx, paginationRequest[model.EndFieldCharInfo]{
		session:     sess,
		baseURL:     BaseUrlChar,
		refererPage: "gacha_char",
		knownSeqIDs: knownSeqIDs,
		buildParams: func(seqID string) url.Values {
			params := url.Values{}
			params.Set("lang", sess.Lang)
			params.Set("token", sess.Token)
			params.Set("server_id", sess.ServerID)
			params.Set("pool_type", poolType)
			if seqID != "" {
				params.Set("seq_id", seqID)
			}
			return params
		},
		parseList: func(body []byte) ([]model.EndFieldCharInfo, bool, string, error) {
			var apiResp model.EndFieldGachaResponse
			if err := json.Unmarshal(body, &apiResp); err != nil {
				return nil, false, "", err
			}
			if apiResp.Code != 0 {
				return nil, false, "", fmt.Errorf("API Error: %s", apiResp.Msg)
			}
			var next string
			if n := len(apiResp.Data.List); n > 0 {
				next = apiResp.Data.List[n-1].SeqID
			}
			return apiResp.Data.List, apiResp.Data.HasMore, next, nil
		},
	})
}

type poolResult struct {
	poolName string
	data     []model.EndFieldWeaponInfo
	err      error
}

// FetchWeaponDataAll 并发抓取账号参与过的所有武器卡池寻访记录，并将发现的武器池 ID 持久化。
// 内部通过容量为 5 的信号量限制并发数，避免武器池数量增长后触发官方接口限流；
// knownSeqIDs 为本地已知记录的只读 SeqID 集合（并发读安全），传入 nil 时执行全量抓取。
// token 为空、ctx 取消或存在武器池但全部抓取失败时返回错误；若账号无武器池记录则返回空切片。
func FetchWeaponDataAll(ctx context.Context, token, serverID, lang string, knownSeqIDs map[string]struct{}) ([]model.EndFieldWeaponInfo, error) {
	if token == "" {
		return nil, fmt.Errorf("token 为空")
	}
	sess := &gachaSession{Token: token, ServerID: serverID, Lang: lang}
	pools, err := fetchWeaponPoolList(ctx, sess)
	if err != nil {
		return nil, fmt.Errorf("获取武器卡池列表失败: %v", err)
	}
	var allData []model.EndFieldWeaponInfo
	successCount := 0

	// 限制武器池详情抓取并发上限为 5，避免卡池增多后瞬时并发过高触发官方限流
	sem := make(chan struct{}, 5)
	poolCh := make(chan poolResult, len(pools))
	for _, pool := range pools {
		go func(poolID, poolName string) {
			sem <- struct{}{}
			defer func() { <-sem }()
			data, err := fetchWeaponDataByPool(ctx, sess, poolID, knownSeqIDs)
			poolCh <- poolResult{poolName: poolName, data: data, err: err}
		}(pool.PoolID, pool.PoolName)
	}
	for n := 0; n < len(pools); n++ {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("操作被取消: %w", ctx.Err())
		case res := <-poolCh:
			if res.err != nil {
				logger.Log.Warn("Failed to fetch specific weapon pool",
					zap.String("pool_name", res.poolName),
					zap.Error(res.err))
				continue
			}
			successCount++
			allData = append(allData, res.data...)
		}
	}
	if len(pools) > 0 && successCount == 0 {
		return nil, fmt.Errorf("未获取到任何武器池详情数据")
	}

	poolIDSet := make(map[string]struct{})
	for _, pool := range pools {
		poolIDSet[pool.PoolID] = struct{}{}
	}
	poolIDs := make([]string, 0, len(poolIDSet))
	for id := range poolIDSet {
		poolIDs = append(poolIDs, id)
	}
	if err := storage.SaveDiscoveredPoolIDs(poolIDs, true); err != nil {
		logger.Log.Error("Failed to save discovered weapon pool IDs", zap.Error(err))
	}

	return allData, nil
}

// fetchWeaponPoolList 获取账号参与过的武器卡池列表。
func fetchWeaponPoolList(ctx context.Context, sess *gachaSession) ([]model.EndFieldWeaponPool, error) {
	var poolResp model.EndFieldWeaponPoolResponse

	err := retry.DoWithContext(ctx, func() error {
		params := url.Values{}
		params.Set("lang", sess.Lang)
		params.Set("token", sess.Token)
		params.Set("server_id", sess.ServerID)

		body, err := sess.get(ctx, BaseUrlWeaponPool, params, "gacha_weapon")
		if err != nil {
			return err
		}
		return json.Unmarshal(body, &poolResp)
	}, retry.DefaultConfig)
	if err != nil {
		return nil, err
	}
	if poolResp.Code != 0 {
		return nil, fmt.Errorf("%s", poolResp.Msg)
	}
	return poolResp.Data, nil
}

// fetchWeaponDataByPool 分页抓取指定武器卡池的寻访记录。
func fetchWeaponDataByPool(ctx context.Context, sess *gachaSession, poolID string, knownSeqIDs map[string]struct{}) ([]model.EndFieldWeaponInfo, error) {
	list, err := fetchPaginated(ctx, paginationRequest[model.EndFieldWeaponInfo]{
		session:     sess,
		baseURL:     BaseUrlWeapon,
		refererPage: "gacha_weapon",
		knownSeqIDs: knownSeqIDs,
		buildParams: func(seqID string) url.Values {
			params := url.Values{}
			params.Set("lang", sess.Lang)
			params.Set("token", sess.Token)
			params.Set("server_id", sess.ServerID)
			params.Set("pool_id", poolID)
			if seqID != "" {
				params.Set("seq_id", seqID)
			}
			return params
		},
		parseList: func(body []byte) ([]model.EndFieldWeaponInfo, bool, string, error) {
			var apiResp model.EndFieldWeaponResponse
			if err := json.Unmarshal(body, &apiResp); err != nil {
				return nil, false, "", err
			}
			if apiResp.Code != 0 {
				return nil, false, "", fmt.Errorf("API Error: %s", apiResp.Msg)
			}
			var next string
			if n := len(apiResp.Data.List); n > 0 {
				next = apiResp.Data.List[n-1].SeqID
			}
			return apiResp.Data.List, apiResp.Data.HasMore, next, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("获取武器池 %s 数据失败: %v", poolID, err)
	}
	return list, nil
}

// GetGrantToken 使用登录获得的临时 shortToken 向鹰角 OAuth2 接口换取账号通行证 Token（hgToken）。
func GetGrantToken(shortToken string) (string, error) {
	reqBody := model.GrantRequest{
		AppCode: AppCodeLogin,
		Token:   shortToken,
		Type:    1,
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败(Grant): %v", err)
	}
	req, err := http.NewRequest("POST", "https://as.hypergryph.com/user/oauth2/v2/grant", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		logger.Log.Error("Network error in Grant step", zap.Error(err))
		return "", fmt.Errorf("网络请求失败(Grant): %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("登录授权请求失败，HTTP 状态码: %d", resp.StatusCode)
	}
	var result model.GrantResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败(Grant): %v", err)
	}
	if result.Status != 0 {
		logger.Log.Error("Grant API returned error", zap.Int("status", result.Status), zap.String("msg", result.Msg))
		return "", fmt.Errorf("登录授权失败: %s", result.Msg)
	}
	return result.Data.Token, nil
}

// GetPlayerBindings 使用通行证 Token（hgToken）获取账号下绑定的终末地角色列表。
// 若该账号未绑定任何终末地角色则返回错误。
func GetPlayerBindings(hgToken string) ([]model.PlayerBindingInfo, error) {
	params := url.Values{}
	params.Add("token", hgToken)
	params.Add("appCode", AppCodeEndfield)
	reqUrl := "https://binding-api-account-prod.hypergryph.com/account/binding/v1/binding_list?" + params.Encode()

	req, err := http.NewRequest("GET", reqUrl, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败(Binding): %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取账号角色绑定列表请求失败，HTTP 状态码: %d", resp.StatusCode)
	}
	var result model.BindingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败(Binding): %v", err)
	}
	if result.Status != 0 {
		return nil, fmt.Errorf("获取绑定列表失败: %s", result.Msg)
	}
	var playerList []model.PlayerBindingInfo
	for _, app := range result.Data.List {
		if app.AppCode == AppCodeEndfield {
			for _, binding := range app.BindingList {
				nickName := "未知博士"
				level := 0
				if len(binding.Roles) > 0 {
					nickName = binding.Roles[0].NickName
					level = binding.Roles[0].Level
				}
				serverType := "unknown"
				if binding.IsOfficial {
					serverType = "official"
				} else {
					// B 站渠道服依赖 ChannelName 文案匹配，若官方调整渠道名需同步更新
					if binding.ChannelName == "bilibili服" {
						serverType = "bilibili"
					}
				}
				playerList = append(playerList, model.PlayerBindingInfo{
					Uid:         binding.Uid,
					NickName:    nickName,
					Level:       level,
					ChannelName: binding.ChannelName,
					IsOfficial:  binding.IsOfficial,
					ServerType:  serverType,
				})
			}
		}
	}
	if len(playerList) == 0 {
		return nil, fmt.Errorf("该账号下未找到终末地的角色信息")
	}
	return playerList, nil
}

// GetU8Token 使用通行证 Token（hgToken）和角色 UID（hgUid）换取游戏内 WebView 寻访接口所需的 U8 Token。
func GetU8Token(hgToken, hgUid string) (string, error) {
	reqBody := model.U8TokenRequest{
		Token: hgToken,
		Uid:   hgUid,
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败(U8Token): %v", err)
	}
	req, err := http.NewRequest("POST", "https://binding-api-account-prod.hypergryph.com/account/binding/v1/u8_token_by_uid", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("网络请求失败(U8Token): %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("获取用户Token请求失败，HTTP 状态码: %d", resp.StatusCode)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var result model.U8TokenResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", fmt.Errorf("解析响应失败(U8Token): %v", err)
	}
	if result.Status != 0 {
		logger.Log.Error("U8Token API error",
			zap.Int("status", result.Status),
			zap.String("msg", result.Msg),
		)
		return "", fmt.Errorf("获取游戏Token失败: %s", result.Msg)
	}
	return result.Data.Token, nil
}

// FetchPoolContent 查询指定卡池的官方详情与 UP 物品配置。
// 当官方接口明确返回 "Pool not found" 时返回包装了 ErrPoolNotFound 的错误，供调用方判定死池清理。
func FetchPoolContent(poolID, serverID, lang string) (*model.PoolContentResponse, error) {
	params := url.Values{}
	params.Set("lang", lang)
	params.Set("pool_id", poolID)
	params.Set("server_id", serverID)

	reqUrl := BaseUrlPoolContent + "?" + params.Encode()
	req, err := http.NewRequest("GET", reqUrl, nil)
	if err != nil {
		return nil, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP Status: %d", resp.StatusCode)
	}

	var result model.PoolContentResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	if result.Code != 0 {
		if result.Msg == "Pool not found" {
			return nil, fmt.Errorf("卡池 %s 不存在: %w", poolID, ErrPoolNotFound)
		}
		return nil, fmt.Errorf("API Error: %s", result.Msg)
	}

	return &result, nil
}
