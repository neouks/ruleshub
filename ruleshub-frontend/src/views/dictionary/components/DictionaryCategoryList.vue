<template>
  <div class="dictionary-category-list">
    <div class="dictionary-category-header">
      <span class="dictionary-category-title">字典分类</span>
    </div>

    <a-spin :spinning="loading">
      <div class="category-list-body">
        <div
          class="dictionary-category-row dictionary-category-row--all"
          :class="{ 'is-selected': !selectedKey }"
          role="button"
          tabindex="0"
          @click="emit('select', '')"
          @keydown.enter.prevent="emit('select', '')"
          @keydown.space.prevent="emit('select', '')"
        >
          <span class="category-name">全部字典</span>
          <a-badge
            class="category-count"
            :count="totalCount"
            show-zero
            :number-style="badgeStyle"
          />
          <span class="category-row-actions" />
        </div>

        <div v-if="categories.length" class="category-row-list">
          <div
            v-for="item in categories"
            :key="item.key"
            class="dictionary-category-row"
            :class="{ 'is-selected': selectedKey === item.key }"
            role="button"
            tabindex="0"
            @click="emit('select', item.key)"
            @keydown.enter.prevent="emit('select', item.key)"
            @keydown.space.prevent="emit('select', item.key)"
          >
            <span class="category-name" :title="item.title || item.key">{{ item.label }}</span>
            <a-badge
              class="category-count"
              :count="item.count"
              show-zero
              :number-style="badgeStyle"
            />
            <span class="category-row-actions" />
          </div>
        </div>

        <a-empty v-else class="category-empty" description="暂无分类" />
      </div>
    </a-spin>
  </div>
</template>

<script setup lang="ts">
import type { CSSProperties } from 'vue';
import {
} from '@ant-design/icons-vue';

interface DictionaryCategoryListItem {
  key: string;
  label: string;
  count: number;
  title?: string;
}

withDefaults(
  defineProps<{
    categories: DictionaryCategoryListItem[];
    selectedKey: string;
    totalCount: number;
    loading?: boolean;
    actionLoading?: boolean;
  }>(),
  {
    loading: false,
    actionLoading: false,
  },
);

const emit = defineEmits<{
  (event: 'select', key: string): void;
}>();

const badgeStyle: CSSProperties = {
  minWidth: '24px',
  height: '20px',
  lineHeight: '20px',
  padding: '0 7px',
  borderRadius: '10px',
  backgroundColor: '#f0f0f0',
  color: '#595959',
  boxShadow: 'none',
  fontSize: '12px',
  fontWeight: 500,
};
</script>

<style lang="scss" scoped>
.dictionary-category-list {
  padding: 12px;
  color: #262626;
}

.dictionary-category-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 36px;
  margin-bottom: 8px;
  padding: 0 2px 8px;
  border-bottom: 1px solid #f0f0f0;
}

.dictionary-category-title {
  font-size: 13px;
  font-weight: 700;
  color: #262626;
  line-height: 1.35;
}

.category-list-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.category-row-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dictionary-category-row {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto 56px;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 0 8px 0 12px;
  border-radius: 6px;
  color: #1677ff;
  cursor: pointer;
  outline: none;
  transition:
    background-color 0.18s ease,
    color 0.18s ease,
    box-shadow 0.18s ease;

  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 7px;
    bottom: 7px;
    width: 3px;
    border-radius: 0 2px 2px 0;
    background: transparent;
    transition: background-color 0.18s ease;
  }

  &:hover {
    background: #fafafa;
  }

  &:focus-visible {
    box-shadow: 0 0 0 2px rgba(22, 119, 255, 0.18);
  }

  &.is-selected {
    background: #f5f5f5;
    color: #1677ff;

    &::before {
      background: #1677ff;
    }

    .category-name {
      font-weight: 700;
    }
  }
}

.dictionary-category-row--all {
  .category-name {
    font-weight: 650;
  }
}

.category-name {
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 14px;
  font-weight: 560;
  line-height: 1.35;
}

.category-count {
  justify-self: end;
}

.category-row-actions {
  width: 56px;
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 2px;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.18s ease;
}

.dictionary-category-row:hover .category-row-actions,
.dictionary-category-row.is-selected .category-row-actions {
  opacity: 1;
  pointer-events: auto;
}

.category-action-btn {
  width: 24px;
  min-width: 24px;
  height: 24px;
  color: #8c8c8c;

  &:hover,
  &:focus {
    color: #262626;
    background: #f0f0f0;
  }
}

.category-action-btn--danger {
  &:hover,
  &:focus {
    color: #ff4d4f;
    background: #fff1f0;
  }
}

.category-empty {
  padding: 14px 0 4px;
}

:deep(.ant-empty-description) {
  color: #8c8c8c;
  font-size: 12px;
}
</style>
