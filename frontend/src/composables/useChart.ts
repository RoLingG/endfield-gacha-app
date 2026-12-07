import { onUnmounted, shallowRef, type Ref } from 'vue';
import Chart, { type ChartConfiguration, type ChartType } from 'chart.js/auto';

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
    // If the canvas is still connected to the DOM during unmount, a parent
    // <Transition> is animating it out — defer Chart.js destroy() so the
    // painted chart stays visible throughout the leave glide instead of flashing blank.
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
