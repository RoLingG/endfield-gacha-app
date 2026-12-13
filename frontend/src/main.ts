import { createApp } from 'vue';
import { createPinia } from 'pinia';
import App from './App.vue';

// 样式按「内嵌字体 → 设计令牌 → 动画 → 全局基础 → 业务模块 → 弹窗 → 窄窗适配 → 主题覆写」顺序加载，确保层叠与日间主题优先级正确
import './styles/fonts.css';
import './styles/tokens.css';
import './styles/animations.css';
import './styles/base.css';
import './styles/auth.css';
import './styles/pool.css';
import './styles/dashboard.css';
import './styles/stats.css';
import './styles/history.css';
import './styles/modals.css';
import './styles/responsive.css';
import './styles/themes.css';

const app = createApp(App);
app.use(createPinia());
app.mount('#app');
