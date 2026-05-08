import { computed, ref } from 'vue';

export const useTableSelection = () => {
  const selectedRowKeys = ref<string[]>([]);

  const rowSelection = computed(() => ({
    selectedRowKeys: selectedRowKeys.value,
    preserveSelectedRowKeys: true,
    onChange: (keys: (string | number)[]) => {
      selectedRowKeys.value = keys.map((item) => String(item));
    },
  }));

  const clearSelection = () => {
    selectedRowKeys.value = [];
  };

  return {
    selectedRowKeys,
    rowSelection,
    clearSelection,
  };
};
