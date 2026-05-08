import { computed, ref, type ComputedRef, type Ref } from 'vue';

type TableColumn = Record<string, unknown>;
type TableColumnsSource = Ref<TableColumn[]> | ComputedRef<TableColumn[]>;

const toColumnKey = (column: TableColumn, index: number) => {
  if (column?.key !== undefined && column?.key !== null && String(column.key).trim()) {
    return String(column.key);
  }

  const dataIndex = column?.dataIndex;
  if (Array.isArray(dataIndex) && dataIndex.length) {
    return dataIndex.join('.');
  }
  if (dataIndex !== undefined && dataIndex !== null && String(dataIndex).trim()) {
    return String(dataIndex);
  }

  return `col_${index}`;
};

const toWidth = (value: unknown, fallback: number) => {
  if (typeof value === 'number' && Number.isFinite(value)) {
    return value;
  }
  if (typeof value === 'string') {
    const parsed = Number.parseFloat(value);
    if (Number.isFinite(parsed)) {
      return parsed;
    }
  }
  return fallback;
};

export const useResizableTableColumns = (columnsSource: TableColumnsSource, fallbackWidth = 180) => {
  const widthMap = ref<Record<string, number>>({});

  const tableColumns = computed(() => {
    return (columnsSource.value || []).map((column, index) => {
      const key = toColumnKey(column, index);
      const baseWidth = toWidth(column?.width, toWidth(column?.minWidth, fallbackWidth));
      const width = widthMap.value[key] ?? baseWidth;
      return {
        ...column,
        width,
        resizable: true,
      };
    });
  });

  const handleResizeColumn = (nextWidth: number, column: TableColumn) => {
    if (!Number.isFinite(nextWidth)) return;
    const key = toColumnKey(column, -1);
    if (!key) return;
    widthMap.value = {
      ...widthMap.value,
      [key]: Math.max(80, Math.round(nextWidth)),
    };
  };

  return {
    tableColumns,
    handleResizeColumn,
  };
};
