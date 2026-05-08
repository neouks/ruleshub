<template>
  <div class="page-container" :class="[customClass]">
    <div v-if="$slots.header || $slots.actions" class="page-header">
      <div class="title-area">
        <slot name="header"></slot>
      </div>
      <div v-if="$slots.actions" class="action-area">
        <slot name="actions"></slot>
      </div>
    </div>
    <div class="page-content">
      <slot></slot>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title?: string;
  customClass?: string;
}>();
</script>

<style lang="scss" scoped>
.page-container {
  padding: 0;
  background: transparent;
  min-height: calc(100vh - #{$header-height} - 72px);
  display: flex;
  flex-direction: column;
  gap: 16px;

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    padding: 2px 4px;

    .page-title {
      font-size: 20px;
      font-weight: 600;
      color: $text-color;
      margin: 0;
    }

    .title-area {
      display: flex;
      align-items: center;
      gap: 10px;
      min-width: 0;
      flex-wrap: wrap;
    }

    .action-area {
      display: flex;
      align-items: center;
      gap: 8px;
      flex-wrap: wrap;
    }
  }

  .page-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
}

@media (max-width: 768px) {
  .page-container {
    min-height: calc(100vh - #{$header-height} - 58px);
    gap: 12px;

    .page-header {
      .page-title {
        font-size: 18px;
      }
    }
  }
}
</style>
