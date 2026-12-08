package export

import (
	"Go_Arknights_Gacha_App/internal/logger"
	"Go_Arknights_Gacha_App/internal/model"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"go.uber.org/zap"
)

// formatTimestamp 将毫秒级 Unix 时间戳字符串格式化为本地时间；解析失败时原样返回。
func formatTimestamp(ts string) string {
	ms, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return ts
	}
	return time.UnixMilli(ms).Format("2006-01-02 15:04:05")
}

// charDisplayName 返回角色导出显示名，优先使用含特殊赠礼文案的 NameText，为空时回退到 CharName。
func charDisplayName(c model.EndFieldCharInfo) string {
	if c.NameText != "" {
		return c.NameText
	}
	return c.CharName
}

// weaponDisplayName 返回武器导出显示名，优先使用含特殊赠礼文案的 NameText，为空时回退到 WeaponName。
func weaponDisplayName(w model.EndFieldWeaponInfo) string {
	if w.NameText != "" {
		return w.NameText
	}
	return w.WeaponName
}

// SaveToCSV 将角色与武器寻访记录导出为 UTF-8（带 BOM）编码的 CSV 文件。
// 当两类记录均非空时会在分区之间插入空行分隔；任一切片为空时跳过对应分区。
func SaveToCSV(filePath string, chars []model.EndFieldCharInfo, weapons []model.EndFieldWeaponInfo) error {
	f, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			fmt.Printf("关闭文件失败: %v\n", cerr)
		}
	}()
	// 写入 UTF-8 BOM，避免 Excel 直接打开 CSV 时中文乱码
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return fmt.Errorf("写入BOM失败: %v", err)
	}
	w := csv.NewWriter(f)
	if len(chars) > 0 {
		if err := w.Write([]string{"角色寻访记录"}); err != nil {
			return err
		}
		if err := w.Write([]string{"时间戳", "干员ID", "干员名", "稀有度", "卡池", "SeqID"}); err != nil {
			return err
		}
		for _, char := range chars {
			row := []string{
				formatTimestamp(char.GachaTs),
				char.CharID,
				charDisplayName(char),
				fmt.Sprintf("%d", char.Rarity),
				char.PoolName,
				char.SeqID,
			}
			if err := w.Write(row); err != nil {
				return err
			}
		}
	}

	if len(chars) > 0 && len(weapons) > 0 {
		if err := w.Write([]string{}); err != nil {
			return err
		}
	}

	if len(weapons) > 0 {
		if err := w.Write([]string{"武器寻访记录"}); err != nil {
			return err
		}
		if err := w.Write([]string{"时间戳", "武器ID", "武器名", "类型", "稀有度", "卡池", "SeqID"}); err != nil {
			return err
		}
		for _, weapon := range weapons {
			row := []string{
				formatTimestamp(weapon.GachaTs),
				weapon.WeaponID,
				weaponDisplayName(weapon),
				weapon.WeaponType,
				fmt.Sprintf("%d", weapon.Rarity),
				weapon.PoolName,
				weapon.SeqID,
			}
			if err := w.Write(row); err != nil {
				return err
			}
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("写入 CSV 失败: %v", err)
	}
	logger.Log.Info("CSV 导出成功", zap.String("path", filePath))
	return nil
}
