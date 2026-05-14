<template>
  <PageContainer>
    <div class="dictionary-layout">
      <aside class="filter-sidebar">
        <CyberCard class="sidebar-card dictionary-category-card" :body-style="{ padding: 0 }">
          <DictionaryCategoryList
            :categories="dictionaryCategoryItems"
            :selected-key="selectedCategory"
            :total-count="dictionaryTotalCount"
            :loading="categoryLoading"
            @select="handleCategorySelect"
          />
        </CyberCard>

        <CyberCard title="更新时间轴" class="timeline-card">
          <a-spin :spinning="timelineLoading">
            <div class="timeline-summary">
              最近 {{ dictionaryTimelineItems.length }} 条更新
            </div>
            <div v-if="dictionaryTimelineItems.length" class="dictionary-timeline-wrap">
              <a-timeline class="dictionary-timeline">
                <a-timeline-item
                  v-for="item in dictionaryTimelineItems"
                  :key="item.id"
                >
                  <div class="timeline-item" @click="handleOpenTimelineDictionary(item.id)">
                    <div class="timeline-item-title" :title="item.name">{{ item.name }}</div>
                    <div class="timeline-item-meta">{{ item.timeText }}</div>
                    <div class="timeline-item-content" :title="item.contentPreview">
                      {{ item.contentPreview }}
                    </div>
                    <div class="timeline-item-extra" v-if="item.category">
                      {{ item.category }}
                    </div>
                  </div>
                </a-timeline-item>
              </a-timeline>
            </div>
            <a-empty v-else description="暂无更新时间轴数据" />
          </a-spin>
        </CyberCard>
      </aside>

      <div class="main-content-panel">
        <CyberCard class="table-card" :body-style="{ padding: 0 }">
          <div class="table-header-toolbar">
            <div class="toolbar-top">
              <div class="toolbar-title">
                <div class="title-main">字典管理</div>
                <div class="title-sub">与后端实时对接，支持增删改查、分类筛选、导入导出</div>
              </div>
              <div class="toolbar-right">
                <a-input
                  v-model:value="keyword"
                  placeholder="搜索字典名称、描述或内容"
                  allow-clear
                  class="keyword-input"
                  @pressEnter="handleSearch"
                />
                <a-button type="primary" @click="handleSearch">搜索</a-button>
                <a-button @click="handleReset">重置</a-button>
                <a-button :loading="exportLoading" @click="handleExport">
                  <template #icon><download-outlined /></template>
                  导出
                </a-button>
                <a-upload
                  :show-upload-list="false"
                  accept=".txt,text/plain"
                  :custom-request="handleImport"
                >
                  <a-button :loading="importLoading">
                    <template #icon><upload-outlined /></template>
                    上传
                  </a-button>
                </a-upload>
                <a-popconfirm
                  v-if="selectedRowKeys.length > 0"
                  title="确认删除选中的字典？"
                  ok-text="确认"
                  cancel-text="取消"
                  @confirm="handleBatchDelete"
                >
                  <a-button danger :loading="batchDeleting">
                    <template #icon><delete-outlined /></template>
                    删除
                  </a-button>
                </a-popconfirm>
                <a-button type="primary" ghost @click="openCreateDictionaryModal">
                  <template #icon><plus-outlined /></template>
                  新建字典
                </a-button>
              </div>
            </div>

            <div class="table-selection-bar" v-if="selectedRowKeys.length">
              <span>已选择 {{ selectedRowKeys.length }} 项</span>
              <a-button type="link" size="small" @click="clearSelection">清空选择</a-button>
            </div>
          </div>

          <transition name="category-table-fade" mode="out-in">
            <div :key="tableTransitionKey" class="category-table-wrap">
              <a-table
                :columns="tableColumns"
                :data-source="data"
                :row-key="getRowKey"
                :row-selection="rowSelection"
                :loading="loading"
                :pagination="pagination"
                table-layout="fixed"
                @change="handleTableChange"
                @resizeColumn="handleResizeColumn"
                size="middle"
                class="cyber-table"
              >
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'name'">
                    <div class="dictionary-name" @click="openEditDictionaryModal(record)">
                      {{ record.name || '-' }}
                    </div>
                  </template>

                  <template v-else-if="column.key === 'category'">
                    <a-tag class="category-tag" :color="getStableTagColor(record.category || '未分类')" :title="record.category || '未分类'">
                      {{ record.category || '未分类' }}
                    </a-tag>
                  </template>

                  <template v-else-if="column.key === 'count'">
                    <span class="entry-count">{{ Number(record.count || 0).toLocaleString() }} 条</span>
                  </template>

                  <template v-else-if="column.key === 'description'">
                    <a-tooltip :title="record.description || '-'">
                      <span class="description-preview">{{ record.description || '-' }}</span>
                    </a-tooltip>
                  </template>

                  <template v-else-if="column.key === 'updated_at'">
                    <span class="updated-at-cell">{{ formatDateTime(record.updated_at) }}</span>
                  </template>

                  <template v-else-if="column.key === 'action'">
                    <a-space class="table-action-icons" size="small">
                      <a-tooltip title="编辑">
                        <a-button
                          type="text"
                          size="small"
                          shape="circle"
                          class="table-action-icon-btn"
                          aria-label="编辑字典"
                          @click="openEditDictionaryModal(record)"
                        >
                          <template #icon><edit-outlined /></template>
                        </a-button>
                      </a-tooltip>
                      <a-popconfirm
                        title="确认删除该字典？"
                        ok-text="确认"
                        cancel-text="取消"
                        @confirm="handleDeleteOne(record.id)"
                      >
                        <a-tooltip title="删除">
                          <a-button
                            type="text"
                            size="small"
                            shape="circle"
                            class="table-action-icon-btn table-action-icon-btn--danger"
                            danger
                            aria-label="删除字典"
                          >
                            <template #icon><delete-outlined /></template>
                          </a-button>
                        </a-tooltip>
                      </a-popconfirm>
                    </a-space>
                  </template>
                </template>
              </a-table>
            </div>
          </transition>
        </CyberCard>
      </div>
    </div>

    <a-modal
      v-model:open="dictionaryModalVisible"
      :title="dictionaryModalMode === 'create' ? '新建字典' : '编辑字典'"
      width="1040px"
      :confirm-loading="dictionarySaving"
      ok-text="保存"
      cancel-text="取消"
      @ok="handleSubmitDictionary"
      @cancel="handleCloseDictionaryModal"
      centered
    >
      <a-spin :spinning="dictionaryModalLoading">
        <div class="dictionary-modal">
          <a-form layout="vertical" class="dictionary-modal-form">
            <div class="dictionary-form-layout">
              <div class="dictionary-form-left">
                <a-form-item label="字典名称" required>
                  <a-input
                    v-model:value="dictionaryForm.name"
                    allow-clear
                    placeholder="请输入字典名称"
                  />
                </a-form-item>

                <a-form-item label="分类">
                  <a-auto-complete
                    v-model:value="dictionaryForm.category"
                    :options="categoryAutoOptions"
                    allow-clear
                    placeholder="选择或输入分类"
                  />
                </a-form-item>

                <a-form-item label="描述">
                  <a-textarea
                    v-model:value="dictionaryForm.description"
                    allow-clear
                    class="dictionary-description-input"
                    :auto-size="{ minRows: 4, maxRows: 8 }"
                    placeholder="请输入字典描述（可选）"
                  />
                </a-form-item>
              </div>

              <div class="dictionary-form-right">
                <a-form-item label="内容（每行一条）" required class="dictionary-content-form-item">
                  <a-textarea
                    v-model:value="dictionaryForm.contentText"
                    :rows="14"
                    placeholder="每行一条字典内容"
                  />
                  <div class="dictionary-content-preview">预计 {{ dictionaryPreviewCount }} 条</div>
                </a-form-item>
              </div>
            </div>
          </a-form>
        </div>
      </a-spin>
    </a-modal>

  </PageContainer>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { message } from 'ant-design-vue';
import {
  DeleteOutlined,
  DownloadOutlined,
  EditOutlined,
  PlusOutlined,
  UploadOutlined,
} from '@ant-design/icons-vue';
import { useTableSelection } from '@/composables/useTableSelection';
import PageContainer from '@/components/PageContainer.vue';
import CyberCard from '@/components/CyberCard.vue';
import DictionaryCategoryList from './components/DictionaryCategoryList.vue';
import {
  createDictionary,
  deleteDictionary,
  exportDictionaries,
  getDictionaryDetail,
  importDictionary,
  listDictionaries,
  listDictionaryCategories,
  updateDictionary,
  type DictionarySavePayload,
} from '@/api/dictionary';
import { formatDateTime } from '@/utils/date';
import { downloadBlob, resolveDownloadFilename } from '@/utils/download';
import { getErrorMessage } from '@/utils/error';
import { isRecord, toRecord } from '@/utils/object';
import { getStableTagColor } from '@/utils/tagColor';
import { useResizableTableColumns } from '@/utils/tableResizable';
import { createTablePagination } from '@/utils/tableState';
import { splitNonEmptyLines } from '@/utils/text';
import type { Dictionary } from '@/types/api';

interface DictionaryRow extends Dictionary {
  category: string;
  count: number;
  content_text: string;
  content: string[];
}

interface UploadRequestOptions {
  file?: File;
  onError?: (error: Error) => void;
  onSuccess?: (response?: unknown) => void;
}

interface TablePaginationChange {
  current: number;
  pageSize: number;
}

interface DictionaryTimelineItem {
  id: string;
  name: string;
  category: string;
  timeText: string;
  contentPreview: string;
  timestamp: number;
}

interface DictionaryCategoryItem {
  key: string;
  label: string;
  count: number;
  title?: string;
}

interface DictionaryCategoryStat {
  name: string;
  count: number;
}

const loading = ref(false);
const timelineLoading = ref(false);
const categoryLoading = ref(false);
const importLoading = ref(false);
const exportLoading = ref(false);
const batchDeleting = ref(false);
const keyword = ref('');
const { selectedRowKeys, rowSelection, clearSelection } = useTableSelection();
const selectedCategory = ref('');
const data = ref<DictionaryRow[]>([]);
const latestDictionaries = ref<DictionaryRow[]>([]);
const categoryOptions = ref<string[]>([]);
const categoryStats = ref<DictionaryCategoryStat[]>([]);
const allDictionaryTotal = ref(0);

const dictionaryModalVisible = ref(false);
const dictionaryModalLoading = ref(false);
const dictionarySaving = ref(false);
const dictionaryModalMode = ref<'create' | 'edit'>('create');
const editingDictionaryId = ref('');
const dictionaryForm = reactive({
  name: '',
  category: '',
  description: '',
  contentText: '',
});

const columns = [
  { title: '字典名称', dataIndex: 'name', key: 'name', width: 170 },
  { title: '分类', dataIndex: 'category', key: 'category', width: 128 },
  { title: '条目数', dataIndex: 'count', key: 'count', width: 88 },
  { title: '描述', dataIndex: 'description', key: 'description', width: 220 },
  { title: '最后更新', dataIndex: 'updated_at', key: 'updated_at', width: 136 },
  { title: '操作', key: 'action', width: 104, align: 'left' },
];
const { tableColumns, handleResizeColumn } = useResizableTableColumns(computed(() => columns));

const pagination = ref(createTablePagination());

const categoryAutoOptions = computed(() =>
  categoryOptions.value.map((item) => ({ value: item }))
);

const dictionaryPreviewCount = computed(() =>
  splitNonEmptyLines(dictionaryForm.contentText).length
);

const dictionaryTotalCount = computed(() => {
  const statTotal = categoryStats.value.reduce((sum, item) => sum + Number(item.count || 0), 0);
  if (statTotal > 0) return statTotal;
  return allDictionaryTotal.value;
});

const dictionaryCategoryItems = computed<DictionaryCategoryItem[]>(() => {
  const statMap = new Map(
    categoryStats.value.map((item) => [normalizeDictionaryCategoryName(item.name), Number(item.count || 0)]),
  );

  return categoryOptions.value
    .map((item) => normalizeDictionaryCategoryName(item))
    .filter((item) => item.length > 0)
    .map((item) => ({
      key: item,
      label: item,
      title: item,
      count: statMap.get(item) ?? 0,
    }))
    .sort((left, right) => {
      const countDiff = right.count - left.count;
      if (countDiff !== 0) return countDiff;
      return left.label.localeCompare(right.label, 'zh-Hans-CN');
    });
});

const tableTransitionKey = computed(() =>
  `${selectedCategory.value || 'all'}-${pagination.value.current}-${pagination.value.pageSize}`
);

const getRowKey = (record: DictionaryRow) => record.id;

const normalizeDictionaryCategoryName = (value: unknown) => {
  return String(value ?? '').trim();
};

const timelineDisplayLimit = 8;

const buildDictionaryContentPreview = (item: DictionaryRow) => {
  const lines = item.content.length
    ? item.content
    : splitNonEmptyLines(item.content_text || '');
  const preview = lines
    .map((line) => line.trim())
    .filter((line) => line.length > 0)
    .slice(0, 3)
    .join(' / ');
  return preview || item.description || '暂无内容';
};

const dictionaryTimelineItems = computed<DictionaryTimelineItem[]>(() => {
  return latestDictionaries.value
    .map((item) => {
      const updatedAtMs = item.updated_at ? new Date(item.updated_at).getTime() : 0;
      const createdAtMs = item.created_at ? new Date(item.created_at).getTime() : 0;
      const timestamp = updatedAtMs || createdAtMs;
      return {
        id: item.id,
        name: item.name || '未命名字典',
        category: item.category || item.type || '',
        timeText: timestamp ? formatDateTime(new Date(timestamp).toISOString()) : '-',
        contentPreview: buildDictionaryContentPreview(item),
        timestamp,
      };
    })
    .sort((left, right) => right.timestamp - left.timestamp)
    .slice(0, timelineDisplayLimit);
});

const unwrapApiData = (res: unknown) => {
  const root = toRecord(res);
  const payload = root.data ?? root;
  if (isRecord(payload) && payload.data !== undefined) {
    return payload.data;
  }
  return payload;
};

const normalizeDictionary = (raw: unknown): DictionaryRow => {
  const payload = toRecord(raw);
  const contentFromArray = Array.isArray(payload.content)
    ? payload.content
      .map((item: unknown) => String(item ?? '').trim())
      .filter((item: string) => item.length > 0)
    : [];
  const contentFromString = typeof payload.content === 'string'
    ? splitNonEmptyLines(payload.content)
    : [];
  const contentFromText = splitNonEmptyLines(payload.content_text || '');
  const content = contentFromArray.length
    ? contentFromArray
    : contentFromString.length
      ? contentFromString
      : contentFromText;
  const contentText = typeof payload.content_text === 'string' && payload.content_text.trim()
    ? payload.content_text
    : content.join('\n');
  const category = normalizeDictionaryCategoryName(payload.category ?? payload.type);
  const count = Number(payload.count);

  return {
    id: String(payload.id ?? ''),
    name: typeof payload.name === 'string' ? payload.name : '',
    category,
    type: category,
    description: typeof payload.description === 'string' ? payload.description : '',
    content,
    content_text: contentText,
    count: Number.isFinite(count) && count >= 0 ? count : content.length,
    created_at: String(payload.created_at ?? ''),
    updated_at: String(payload.updated_at ?? payload.created_at ?? ''),
  };
};

const parseDictionaryList = (res: unknown) => {
  const payload = unwrapApiData(res);
  const dataBlock = toRecord(payload);
  let rawItems: unknown[] = [];

  if (Array.isArray(payload)) rawItems = payload;
  else if (Array.isArray(dataBlock.data)) rawItems = dataBlock.data;
  else if (Array.isArray(dataBlock.items)) rawItems = dataBlock.items;
  else if (Array.isArray(dataBlock.list)) rawItems = dataBlock.list;

  const items = rawItems.map((item) => normalizeDictionary(item));
  const total = Number(dataBlock.total ?? dataBlock.count ?? items.length) || items.length;

  return { items, total };
};

const parseCategoryList = (res: unknown) => {
  const payload = unwrapApiData(res);
  const dataBlock = toRecord(payload);
  const rawItems = Array.isArray(dataBlock.items)
    ? dataBlock.items
    : Array.isArray(payload)
      ? payload
      : [];
  const rawStats = Array.isArray(dataBlock.stats)
    ? dataBlock.stats
    : Array.isArray(dataBlock.items_with_count)
      ? dataBlock.items_with_count
      : [];

  const items = rawItems
    .map((item: unknown) => {
      if (isRecord(item)) {
        return normalizeDictionaryCategoryName(item.name ?? item.category ?? item.type);
      }
      return normalizeDictionaryCategoryName(item);
    })
    .filter((item: string) => item.length > 0);

  const stats = rawStats
    .map((item: unknown) => {
      const record = toRecord(item);
      const name = normalizeDictionaryCategoryName(record.name ?? record.category ?? record.type);
      const count = Number(record.count);
      return {
        name,
        count: Number.isFinite(count) && count >= 0 ? count : 0,
      };
    })
    .filter((item: DictionaryCategoryStat) => item.name.length > 0);

  return { items, stats };
};

const applyCategoryOptions = (items: string[]) => {
  const merged = [
    selectedCategory.value,
    dictionaryForm.category,
    ...items,
  ]
    .map((item) => normalizeDictionaryCategoryName(item))
    .filter((item) => item.length > 0);
  categoryOptions.value = Array.from(new Set(merged));
};

const mergeCategoryOptionsFromRows = (rows: DictionaryRow[]) => {
  const items = rows
    .map((item) => normalizeDictionaryCategoryName(item.category || item.type))
    .filter((item) => item.length > 0);
  applyCategoryOptions([...categoryOptions.value, ...items]);
};

const fetchCategories = async () => {
  categoryLoading.value = true;
  try {
    const res = await listDictionaryCategories('');
    const parsed = parseCategoryList(res);
    applyCategoryOptions(parsed.items);
    categoryStats.value = parsed.stats;
  } catch (error) {
    console.error('Failed to fetch dictionary categories', error);
  } finally {
    categoryLoading.value = false;
  }
};

const buildDictionaryListParams = (page: number, pageSize: number) => ({
  page,
  page_size: pageSize,
  keyword: keyword.value.trim() || undefined,
  category: selectedCategory.value || undefined,
});

const fetchLatestDictionaries = async () => {
  timelineLoading.value = true;
  try {
    const res = await listDictionaries(buildDictionaryListParams(1, timelineDisplayLimit));
    latestDictionaries.value = parseDictionaryList(res).items;
  } catch (error) {
    console.error('Failed to fetch latest dictionaries', error);
    latestDictionaries.value = [];
  } finally {
    timelineLoading.value = false;
  }
};

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listDictionaries(
      buildDictionaryListParams(pagination.value.current, pagination.value.pageSize)
    );
    const parsed = parseDictionaryList(res);
    data.value = parsed.items;
    pagination.value.total = parsed.total;
    if (!selectedCategory.value) {
      allDictionaryTotal.value = parsed.total;
    }
    mergeCategoryOptionsFromRows(parsed.items);
    void fetchLatestDictionaries();
  } catch (error: unknown) {
    console.error('Failed to fetch dictionaries', error);
    message.error(getErrorMessage(error, '获取字典列表失败'));
  } finally {
    loading.value = false;
  }
};

const handleOpenTimelineDictionary = (id: string) => {
  const record = latestDictionaries.value.find((item) => item.id === id)
    || data.value.find((item) => item.id === id);
  if (!record) return;
  openEditDictionaryModal(record);
};

const handleTableChange = (pag: TablePaginationChange) => {
  pagination.value.current = pag.current;
  pagination.value.pageSize = pag.pageSize;
  fetchData();
};

const handleSearch = () => {
  pagination.value.current = 1;
  fetchData();
};

const handleReset = () => {
  keyword.value = '';
  selectedCategory.value = '';
  pagination.value.current = 1;
  fetchData();
};

const buildDictionarySavePayload = (): DictionarySavePayload | null => {
  const name = dictionaryForm.name.trim();
  const category = normalizeDictionaryCategoryName(dictionaryForm.category);
  const contentLines = splitNonEmptyLines(dictionaryForm.contentText);
  const contentText = contentLines.join('\n');
  if (!name) {
    message.warning('字典名称不能为空');
    return null;
  }
  if (!contentLines.length) {
    message.warning('字典内容不能为空');
    return null;
  }
  return {
    name,
    category: category || undefined,
    type: category || undefined,
    description: dictionaryForm.description.trim() || undefined,
    content_text: contentText,
  };
};

const fillDictionaryForm = (item: DictionaryRow) => {
  dictionaryForm.name = item.name || '';
  dictionaryForm.category = normalizeDictionaryCategoryName(item.category || item.type);
  dictionaryForm.description = item.description || '';
  dictionaryForm.contentText = item.content_text || '';
};

const resetDictionaryForm = () => {
  dictionaryForm.name = '';
  dictionaryForm.category = selectedCategory.value || '';
  dictionaryForm.description = '';
  dictionaryForm.contentText = '';
};

const openCreateDictionaryModal = () => {
  dictionaryModalMode.value = 'create';
  editingDictionaryId.value = '';
  resetDictionaryForm();
  dictionaryModalLoading.value = false;
  dictionaryModalVisible.value = true;
};

const openEditDictionaryModal = async (record: DictionaryRow) => {
  if (!record?.id) return;
  dictionaryModalMode.value = 'edit';
  editingDictionaryId.value = record.id;
  dictionaryModalVisible.value = true;
  dictionaryModalLoading.value = true;
  fillDictionaryForm(record);

  try {
    const res = await getDictionaryDetail(record.id);
    const detailRaw = unwrapApiData(res);
    fillDictionaryForm(normalizeDictionary(detailRaw));
  } catch (error: unknown) {
    console.error('Failed to fetch dictionary detail', error);
    message.warning('获取详情失败，已回退到列表数据');
  } finally {
    dictionaryModalLoading.value = false;
  }
};

const handleCloseDictionaryModal = () => {
  dictionaryModalLoading.value = false;
  dictionarySaving.value = false;
};

const handleSubmitDictionary = async () => {
  const payload = buildDictionarySavePayload();
  if (!payload) return;

  dictionarySaving.value = true;
  try {
    if (dictionaryModalMode.value === 'create') {
      await createDictionary(payload);
      message.success('字典创建成功');
    } else if (editingDictionaryId.value) {
      await updateDictionary(editingDictionaryId.value, payload);
      message.success('字典更新成功');
    }
    dictionaryModalVisible.value = false;
    await fetchCategories();
    await fetchData();
  } catch (error: unknown) {
    console.error('Save dictionary failed', error);
    message.error(getErrorMessage(error, '保存失败'));
  } finally {
    dictionarySaving.value = false;
  }
};

const handleDeleteOne = async (id: string) => {
  if (!id) return;
  try {
    await deleteDictionary(id);
    message.success('删除成功');
    selectedRowKeys.value = selectedRowKeys.value.filter((item) => item !== id);
    await fetchData();
  } catch (error: unknown) {
    console.error('Delete dictionary failed', error);
    message.error(getErrorMessage(error, '删除失败'));
  }
};

const handleBatchDelete = async () => {
  if (!selectedRowKeys.value.length) {
    message.warning('请先勾选要删除的字典');
    return;
  }

  batchDeleting.value = true;
  try {
    const ids = [...selectedRowKeys.value];
    const results = await Promise.allSettled(ids.map((id) => deleteDictionary(id)));
    const successCount = results.filter((item) => item.status === 'fulfilled').length;
    const failCount = results.length - successCount;

    if (successCount > 0) message.success(`已删除 ${successCount} 条字典`);
    if (failCount > 0) message.warning(`${failCount} 条删除失败，请重试`);

    selectedRowKeys.value = [];
    await fetchData();
  } catch (error: unknown) {
    console.error('Batch delete dictionaries failed', error);
    message.error(getErrorMessage(error, '批量删除失败'));
  } finally {
    batchDeleting.value = false;
  }
};

const ensureTxtSuffix = (raw: string) => {
  const value = raw.trim();
  if (!value) return value;
  if (/\.txt$/i.test(value)) return value;
  if (/\.[^./\\]+$/.test(value)) return value.replace(/\.[^./\\]+$/, '.txt');
  return `${value}.txt`;
};

const getSelectedDictionaryNameForExport = async () => {
  if (!selectedRowKeys.value.length) {
    message.warning('请先勾选一个字典');
    return '';
  }
  if (selectedRowKeys.value.length > 1) {
    message.warning('字典导出仅支持单个，请只勾选一个字典');
    return '';
  }

  const selectedId = selectedRowKeys.value[0];
  const localRecord = data.value.find((item) => item.id === selectedId);
  const localName = localRecord?.name?.trim();
  if (localName) return localName;

  try {
    const res = await getDictionaryDetail(selectedId);
    const detailRaw = unwrapApiData(res);
    const detail = toRecord(detailRaw);
    const detailName = String(detail.name ?? '').trim();
    if (detailName) return detailName;
  } catch (error) {
    console.error('Resolve dictionary name for export failed', error);
  }

  message.warning('未获取到选中字典名称，请重试');
  return '';
};

const handleExport = async () => {
  const exportName = await getSelectedDictionaryNameForExport();
  if (!exportName) {
    return;
  }

  exportLoading.value = true;
  try {
    const response = await exportDictionaries({ name: exportName });
    const blob = response.data;
    const fallbackBase = exportName || `dictionaries-export-${new Date().toISOString().slice(0, 10)}`;
    const fileName = resolveDownloadFilename(
      response.headers as Record<string, unknown>,
      ensureTxtSuffix(fallbackBase),
      ensureTxtSuffix,
    );
    downloadBlob(blob, fileName);
    message.success('导出成功');
  } catch (error: unknown) {
    console.error('Export dictionaries failed', error);
    message.error(getErrorMessage(error, '导出失败'));
  } finally {
    exportLoading.value = false;
  }
};

const handleImport = async (options: UploadRequestOptions) => {
  const file = options.file;
  if (!file) {
    message.error('未获取到导入文件');
    options.onError?.(new Error('file is required'));
    return;
  }
  if (!file.name.toLowerCase().endsWith('.txt')) {
    message.warning('字典导入仅支持 .txt 文件');
    options.onError?.(new Error('invalid file type'));
    return;
  }

  const formData = new FormData();
  formData.append('file', file);
  if (selectedCategory.value) {
    formData.append('category', selectedCategory.value);
    formData.append('type', selectedCategory.value);
  }

  importLoading.value = true;
  try {
    const res = await importDictionary(formData);
    message.success('导入成功');
    options.onSuccess?.(res);
    pagination.value.current = 1;
    await fetchCategories();
    await fetchData();
  } catch (error: unknown) {
    console.error('Import dictionary failed', error);
    message.error(getErrorMessage(error, '导入失败'));
    options.onError?.(new Error(getErrorMessage(error, '导入失败')));
  } finally {
    importLoading.value = false;
  }
};

const handleCategorySelect = (path: string) => {
  const normalizedPath = normalizeDictionaryCategoryName(path);
  if (selectedCategory.value === normalizedPath) return;
  selectedCategory.value = normalizedPath;
  pagination.value.current = 1;
  fetchData();
};

onMounted(() => {
  const init = async () => {
    await fetchCategories();
    await fetchData();
  };
  init();
});
</script>

<style lang="scss" scoped>
.dictionary-layout {
  display: flex;
  gap: 20px;
  height: 100%;
  align-items: flex-start;

  .filter-sidebar {
    width: 280px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 14px;

    .sidebar-card {
      :deep(.card-body) {
        padding: 16px;
      }
    }

    .dictionary-category-card {
      :deep(.card-body) {
        padding: 0;
      }
    }

    .timeline-card {
      border-color: rgba($primary-color, 0.2);

      :deep(.card-header) {
        background: linear-gradient(90deg, rgba($primary-color, 0.08), rgba($primary-color, 0.02));
        border-bottom-color: rgba($primary-color, 0.14);
      }

      :deep(.card-body) {
        padding: 12px 12px 10px;
      }

      .timeline-summary {
        margin-bottom: 10px;
        padding: 6px 8px;
        border: 1px solid rgba($primary-color, 0.18);
        background: rgba($primary-color, 0.05);
        font-size: 12px;
        color: $text-color-secondary;
      }

      .dictionary-timeline-wrap {
        max-height: 390px;
        overflow: auto;
        padding-right: 2px;

        &::-webkit-scrollbar {
          width: 6px;
        }

        &::-webkit-scrollbar-track {
          background: transparent;
        }

        &::-webkit-scrollbar-thumb {
          background: rgba($primary-color, 0.22);
          border-radius: 999px;
        }
      }

      .dictionary-timeline {
        :deep(.ant-timeline-item) {
          padding-bottom: 14px;
        }

        :deep(.ant-timeline-item-head) {
          width: 10px;
          height: 10px;
          border-color: rgba($primary-color, 0.32);
        }

        :deep(.ant-timeline-item-tail) {
          border-inline-start-color: rgba($primary-color, 0.18);
        }

        :deep(.ant-timeline-item-content) {
          padding-inline-start: 12px;
          top: -4px;
        }
      }

      .timeline-item {
        border: 1px solid rgba($primary-color, 0.14);
        border-radius: 8px;
        padding: 8px 10px;
        background: rgba(#ffffff, 0.75);
        cursor: pointer;
        transition: border-color 0.2s ease, background-color 0.2s ease, transform 0.2s ease;

        &:hover {
          border-color: rgba($primary-color, 0.32);
          background: rgba($primary-color, 0.07);
          transform: translateX(1px);
        }
      }

      .timeline-item-title {
        font-size: 13px;
        font-weight: 600;
        color: $text-color;
        line-height: 1.35;
        @include text-ellipsis;
      }

      .timeline-item-meta {
        margin-top: 4px;
        font-size: 12px;
        color: $text-color-secondary;
      }

      .timeline-item-content {
        margin-top: 6px;
        color: #393b3d;
        font-size: 12px;
        line-height: 1.45;
        display: -webkit-box;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        overflow: hidden;
      }

      .timeline-item-extra {
        margin-top: 6px;
        color: $primary-600;
        font-size: 12px;
        @include text-ellipsis;
      }
    }
  }

  .main-content-panel {
    flex: 1;
    min-width: 0;

    .table-card {
      height: 100%;

      .table-header-toolbar {
        width: 100%;
        padding: 16px;
        border-bottom: 1px solid #e5edf8;
        background: linear-gradient(180deg, #ffffff 0%, #fbfdff 100%);
        display: flex;
        flex-direction: column;
        gap: 12px;

        .toolbar-top {
          display: flex;
          justify-content: space-between;
          align-items: flex-start;
          gap: 12px;
          flex-wrap: wrap;
        }

        .toolbar-title {
          min-width: 320px;

          .title-main {
            font-size: 16px;
            font-weight: 700;
            color: $text-color;
            line-height: 1.2;
          }

          .title-sub {
            margin-top: 4px;
            font-size: 12px;
            color: $text-color-secondary;
            line-height: 1.4;
          }
        }

        .toolbar-right {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          gap: 8px;

          .keyword-input {
            width: 320px;
          }
        }

        :deep(.ant-btn-default),
        :deep(.ant-input),
        :deep(.ant-input-affix-wrapper) {
          background: transparent;
          border-color: rgba($primary-color, 0.38);
          box-shadow: none;
        }

        :deep(.ant-input-affix-wrapper .ant-input) {
          background: transparent;
        }

        :deep(.ant-btn-default:hover),
        :deep(.ant-btn-default:focus),
        :deep(.ant-input:hover),
        :deep(.ant-input:focus),
        :deep(.ant-input-affix-wrapper:hover),
        :deep(.ant-input-affix-wrapper-focused) {
          background: transparent;
          border-color: rgba($primary-color, 0.55);
          box-shadow: none;
        }

        .table-selection-bar {
          width: 100%;
          padding: 8px 12px;
          border: 1px solid rgba($primary-color, 0.38);
          background: transparent;
          display: flex;
          align-items: center;
          justify-content: space-between;
          font-size: 12px;
          color: $primary-600;
        }
      }

      .cyber-table {
        :deep(.ant-table-content) {
          overflow-x: hidden !important;
        }

        :deep(.ant-table table) {
          width: 100% !important;
          min-width: 0 !important;
          table-layout: fixed !important;
        }

        :deep(.ant-table-cell) {
          padding: 6px 8px !important;
          overflow: hidden;
        }

        :deep(.ant-table-selection-column) {
          width: 36px !important;
          min-width: 36px !important;
          padding-inline: 8px !important;
        }

        .dictionary-name {
          display: block;
          color: #3182ce;
          font-weight: 500;
          cursor: pointer;
          @include text-ellipsis;

          &:hover {
            text-decoration: underline;
            color: #2b6cb0;
          }
        }

        .entry-count {
          font-weight: 500;
          color: $text-color;
        }

        .category-tag {
          max-width: 100%;
          overflow: hidden;
          text-overflow: ellipsis;
          vertical-align: middle;
        }

        .description-preview {
          display: inline-block;
          max-width: 100%;
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;
          color: $text-color-secondary;
        }

        .updated-at-cell {
          display: block;
          color: $text-color-secondary;
          @include text-ellipsis;
        }

        .table-action-icons {
          white-space: nowrap;
        }

        .table-action-icon-btn {
          width: 28px;
          min-width: 28px;
          height: 28px;
          color: $primary-color;
          border-radius: 50%;
          transition: background-color 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;

          &:hover,
          &:focus {
            color: $primary-600;
            background: rgba($primary-color, 0.1);
            box-shadow: 0 0 0 1px rgba($primary-color, 0.18) inset;
          }
        }

        .table-action-icon-btn--danger {
          color: $error-color;

          &:hover,
          &:focus {
            color: $error-color;
            background: rgba($error-color, 0.1);
            box-shadow: 0 0 0 1px rgba($error-color, 0.18) inset;
          }
        }

        :deep(.ant-tag) {
          margin-inline-end: 0;
          margin-bottom: 0;
        }

        :deep(.ant-space) {
          display: inline-flex;
          gap: 4px !important;
        }

        :deep(.table-action-icon-btn .anticon) {
          font-size: 14px;
        }
      }
    }
  }
}

.dictionary-modal {
  .dictionary-form-layout {
    display: grid;
    grid-template-columns: 320px minmax(0, 1fr);
    gap: 16px;
    align-items: stretch;
  }

  .dictionary-form-left,
  .dictionary-form-right {
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .dictionary-form-left {
    :deep(.dictionary-description-input.ant-input) {
      resize: vertical;
      min-height: 112px;
    }
  }

  .dictionary-form-right {
    :deep(.dictionary-content-form-item) {
      margin-bottom: 0;
      flex: 1;
      display: flex;
      flex-direction: column;
    }

    :deep(.dictionary-content-form-item > .ant-form-item-control) {
      flex: 1;
      display: flex;
      flex-direction: column;
    }

    :deep(.dictionary-content-form-item .ant-form-item-control-input) {
      flex: 1;
    }

    :deep(.dictionary-content-form-item .ant-form-item-control-input-content) {
      height: 100%;
      display: flex;
      flex-direction: column;
    }

    :deep(.dictionary-content-form-item textarea.ant-input) {
      height: 100% !important;
      min-height: 320px;
      resize: vertical;
    }
  }

  .dictionary-content-preview {
    margin-top: 8px;
    font-size: 12px;
    color: $text-color-secondary;
  }

  :deep(.ant-form-item) {
    margin-bottom: 10px;
  }
}

.category-table-fade-enter-active,
.category-table-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.category-table-fade-enter-from,
.category-table-fade-leave-to {
  opacity: 0;
  transform: translateY(4px);
}

@keyframes category-node-open {
  from {
    opacity: 0.8;
    transform: translateY(-1px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 1400px) {
  .dictionary-layout {
    .main-content-panel {
      .table-card {
        .table-header-toolbar {
          .toolbar-right {
            .keyword-input {
              width: 280px;
            }
          }
        }
      }
    }
  }
}

@media (max-width: 1100px) {
  .dictionary-layout {
    flex-direction: column;

    .filter-sidebar {
      width: 100%;
      position: static;

      .timeline-card {
        .dictionary-timeline-wrap {
          max-height: 280px;
        }
      }
    }

    .main-content-panel {
      width: 100%;

      .table-card {
        .table-header-toolbar {
          .toolbar-title {
            min-width: 0;
            width: 100%;
          }

          .toolbar-right {
            width: 100%;

            .keyword-input {
              width: 100%;
            }
          }
        }
      }
    }
  }

  .dictionary-modal {
    .dictionary-form-layout {
      grid-template-columns: minmax(0, 1fr);
      gap: 0;
    }

    .dictionary-form-right {
      :deep(.dictionary-content-form-item textarea.ant-input) {
        min-height: 260px;
      }
    }
  }
}
</style>
