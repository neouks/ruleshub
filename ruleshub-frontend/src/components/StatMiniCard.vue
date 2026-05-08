<template>
  <div class="stat-mini-card">
    <div class="stat-header">
      <div class="stat-label">{{ label }}</div>
      <div v-if="$slots.icon" class="stat-icon">
        <slot name="icon"></slot>
      </div>
    </div>
    <div class="stat-main">
      <span class="value">{{ value }}</span>
      <span class="unit" v-if="unit">{{ unit }}</span>
    </div>
    <div v-if="trend !== undefined" class="stat-sub">
      <span class="trend" :class="trend >= 0 ? 'up' : 'down'">
        {{ trend >= 0 ? '+' : '' }}{{ trend }}%
      </span>
      <span class="period">{{ trendLabel }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    label: string;
    value: string | number;
    unit?: string;
    trend?: number;
    trendLabel?: string;
  }>(),
  {
    trendLabel: '较上周',
  }
);
</script>

<style lang="scss" scoped>
.stat-mini-card {
  background: $surface-bg;
  padding: 16px 18px;
  border-radius: $card-radius;
  border: 1px solid $border-color;
  transition: border-color 0.2s ease;

  &:hover {
    border-color: rgba($primary-color, 0.3);
  }

  .stat-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    margin-bottom: 8px;

    .stat-icon {
      width: 26px;
      height: 26px;
      border-radius: 5px;
      @include flex-center;
      background: rgba($primary-color, 0.08);
      color: $primary-color;
      font-size: 15px;
    }
  }

  .stat-label {
    color: $text-color-secondary;
    font-size: 13px;
    line-height: 1.3;
  }

  .stat-main {
    margin-bottom: 6px;
    display: flex;
    align-items: baseline;
    gap: 4px;

    .value {
      font-size: 26px;
      font-weight: 700;
      color: $text-color;
      line-height: 1.1;
    }

    .unit {
      font-size: 12px;
      color: $text-color-secondary;
    }
  }

  .stat-sub {
    font-size: 12px;

    .trend {
      font-weight: 600;
      margin-right: 4px;

      &.up {
        color: $primary-color;
      }

      &.down {
        color: $text-color-secondary;
      }
    }

    .period {
      color: $text-color-secondary;
    }
  }
}

@media (max-width: 768px) {
  .stat-mini-card {
    padding: 14px;

    .stat-main {
      .value {
        font-size: 22px;
      }
    }
  }
}
</style>
