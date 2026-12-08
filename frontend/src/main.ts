import { createApp } from 'vue';
import { createPinia } from 'pinia';
import App from './App.vue';

// 样式按「设计令牌 → 动画 → 基础布局 → 主题覆写」顺序加载，确保日间主题规则优先级正确
import './styles/tokens.css';
import './styles/animations.css';
import './styles/base.css';
import './styles/themes.css';

const app = createApp(App);
app.use(createPinia());
app.mount('#app');
