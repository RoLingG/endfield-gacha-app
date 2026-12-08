import { onUnmounted, shallowRef, type Ref } from 'vue';
import Chart, { type ChartConfiguration, type ChartType } from 'chart.js/auto';

/**
 * Chart.js 实例生命周期封装。
 * 卸载时若 canvas 仍挂载在 DOM 中（说明父级 `<Transition>` 正在播放离场动画），
 * 延迟 200ms 再销毁实例，避免离场瞬间画布闪白。
 */
export function useChart<TType extends ChartType = ChartType>(
  canvasRef: Ref<HTMLCanvasElement | null>,
) {
  const chart = shallowRef<Chart<TType> | null>(null);

  function destroy(): void {
    if (chart.value) {
      chart.value.destroy();
      chart.value = null;
    }
  }

  function render(config: ChartConfiguration<TType>): Chart<TType> | null {
    destroy();
    const canvas = canvasRef.value;
    if (!canvas) return null;
    const instance = new Chart(canvas, config);
    chart.value = instance;
    return instance;
  }

  onUnmounted(() => {
    const instance = chart.value;
    if (!instance) return;
    chart.value = null;
    // canvas 仍在 DOM 内时延后销毁，确保父级离场过渡期间图表画面保持可见
    if (instance.canvas?.isConnected) {
      window.setTimeout(() => {
        instance.destroy();
      }, 200);
    } else {
      instance.destroy();
    }
  });

  return {
    chart,
    render,
    destroy,
  };
}
