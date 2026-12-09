<script setup lang="ts">
import {
  ArcElement,
  Chart as ChartJS,
  Legend,
  Title,
  Tooltip,
} from 'chart.js';
import { Doughnut } from 'vue-chartjs';

ChartJS.register(ArcElement, Title, Tooltip, Legend)

const props = withDefaults(
  defineProps<{
    labels: string[]
    data: number[]
    label?: string
    colors?: string[]
    cutout?: string | number
  }>(),
  {
    label: 'Data',
    colors: () => [
      '#42b883',
      '#35495e',
      '#f59e0b',
      '#ef4444',
      '#3b82f6',
      '#8b5cf6',
      '#ec4899',
      '#14b8a6',
    ],
    cutout: '60%',
  },
)

const chartData = computed(() => ({
  labels: props.labels,
  datasets: [
    {
      label: props.label,
      data: props.data,
      backgroundColor: props.labels.map(
        (_, i) => props.colors[i % props.colors.length],
      ),
      borderWidth: 2,
    },
  ],
}))

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  cutout: props.cutout,
  plugins: {
    legend: {
      position: 'bottom' as const,
    },
  },
}))
</script>

<template>
  <div class="h-72">
    <Doughnut :data="chartData" :options="chartOptions" />
  </div>
</template>