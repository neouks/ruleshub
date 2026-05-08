<template>
  <PageContainer>
    <div class="fingerprint-layout">
      <div class="fingerprint-main-content">
        <CyberCard class="table-card" :body-style="{ padding: 0 }">
          <div class="table-header-toolbar">
            <div class="toolbar-top">
              <div class="toolbar-title">
                <div class="title-main">产品指纹</div>
                <div class="title-sub">与后端实时对接，支持检索、编辑、删除与导出</div>
              </div>
              <div class="toolbar-right">
                <a-input
                  v-model:value="keyword"
                  placeholder="搜索指纹名称或 DSL"
                  allow-clear
                  class="keyword-input"
                  @pressEnter="handleSearch"
                />
                <a-button type="primary" @click="handleSearch">搜索</a-button>
                <a-button :loading="exportLoading" @click="handleExport">
                  <template #icon><download-outlined /></template>
                  导出
                </a-button>
                <a-upload
                  :show-upload-list="false"
                  accept=".yaml,.yml,text/yaml,application/x-yaml"
                  :custom-request="handleImportFingerprints"
                >
                  <a-button :loading="importLoading">
                    <template #icon><upload-outlined /></template>
                    导入
                  </a-button>
                </a-upload>
                <a-popconfirm
                  v-if="selectedRowKeys.length > 0"
                  title="确认删除选中的指纹？"
                  ok-text="确认"
                  cancel-text="取消"
                  @confirm="handleBatchDelete"
                >
                  <a-button danger :loading="batchDeleting">
                    <template #icon><delete-outlined /></template>
                    删除
                  </a-button>
                </a-popconfirm>
                <a-button type="primary" ghost @click="handleOpenCreateModal">
                  <template #icon><plus-outlined /></template>
                  新增指纹
                </a-button>
              </div>
            </div>

            <div class="latest-update-bar">
              <clock-circle-outlined />
              <span class="label">指纹库最后一次修改时间</span>
              <span class="value">{{ latestUpdatedAtDisplay }}</span>
            </div>

            <div class="table-selection-bar" v-if="selectedRowKeys.length">
              <span>已选择 {{ selectedRowKeys.length }} 项</span>
              <a-button type="link" size="small" @click="clearSelection">清空选择</a-button>
            </div>
          </div>

          <transition name="table-page-fade" mode="out-in">
            <div :key="tablePageTransitionKey">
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
                  <template v-if="column.key === 'id'">
                    <span class="id-cell" :title="record.id">{{ formatId(record.id) }}</span>
                  </template>

                  <template v-else-if="column.key === 'name'">
                    <div
                      class="fingerprint-name"
                      :title="record.name || '-'"
                      @click="handleOpenDetail(record)"
                    >
                      {{ formatFingerprintName(record.name) }}
                    </div>
                  </template>

                  <template v-else-if="column.key === 'tags'">
                    <div class="table-tags">
                      <a-tag
                        v-for="(tag, index) in getVisibleTags(record.tags)"
                        :key="`table-tag-${record.id}-${index}`"
                      >
                        {{ tag }}
                      </a-tag>
                      <a-tooltip v-if="getHiddenTagCount(record.tags)" :title="getTagTooltip(record.tags)">
                        <a-tag>+{{ getHiddenTagCount(record.tags) }}</a-tag>
                      </a-tooltip>
                      <span v-if="!record.tags || record.tags.length === 0">-</span>
                    </div>
                  </template>

                  <template v-else-if="column.key === 'path'">
                    <a-tooltip :title="formatPathTooltip(record.path)">
                      <code class="path-preview">{{ formatPathPreview(record.path) }}</code>
                    </a-tooltip>
                  </template>

                  <template v-else-if="column.key === 'dsl'">
                    <div class="dsl-preview-wrap" v-if="record.dsl && record.dsl.length">
                      <a-tooltip :title="record.dsl[0]">
                        <code class="dsl-preview">{{ truncateText(record.dsl[0], 120) }}</code>
                      </a-tooltip>
                      <a-tag v-if="record.dsl.length > 1">+{{ record.dsl.length - 1 }}</a-tag>
                    </div>
                    <span v-else>-</span>
                  </template>

                  <template v-else-if="column.key === 'updated_at'">
                    <span>{{ formatDateTime(record.updated_at) }}</span>
                  </template>
                </template>
              </a-table>
            </div>
          </transition>
        </CyberCard>
      </div>

      <aside class="timeline-sidebar">
        <CyberCard class="timeline-card" title="更新时间轴">
          <div class="timeline-summary">
            共展示最近 {{ fingerprintTimelineItems.length }} 条变更
          </div>
          <div v-if="fingerprintTimelineItems.length" class="timeline-wrap">
            <a-timeline class="fingerprint-timeline">
              <a-timeline-item
                v-for="item in fingerprintTimelineItems"
                :key="item.id"
              >
                <div
                  class="timeline-item"
                  :class="{ 'timeline-item--active': detailModalVisible && detailData?.id === item.id }"
                  @click="handleOpenDetailById(item.id)"
                >
                  <div class="timeline-item-title">{{ item.name }}</div>
                  <div class="timeline-item-meta">{{ item.timeText }}</div>
                  <div class="timeline-item-extra" v-if="item.tagCount > 0">
                    <span>Tags {{ item.tagCount }}</span>
                  </div>
                </div>
              </a-timeline-item>
            </a-timeline>
          </div>
          <a-empty v-else description="暂无时间轴数据" />
        </CyberCard>
      </aside>
    </div>

    <a-modal
      v-model:open="createModalVisible"
      title="新增指纹"
      width="720px"
      :footer="null"
      :body-style="{ padding: '18px 22px' }"
      @cancel="handleCloseCreateModal"
      centered
    >
      <div class="fingerprint-create-modal">
        <a-form layout="vertical">
          <a-form-item label="指纹名称" required>
            <a-input v-model:value="createForm.name" allow-clear placeholder="请输入指纹名称" />
          </a-form-item>

          <a-form-item label="Tags（逗号分隔）">
            <a-input v-model:value="createForm.tagsText" allow-clear placeholder="例如：web, nginx" />
          </a-form-item>

          <a-form-item label="Path（每行一条）">
            <a-textarea
              v-model:value="createForm.pathText"
              :rows="3"
              placeholder="每行一个 path，例如 /admin 或 /login"
            />
          </a-form-item>

          <a-form-item label="DSL 规则（每行一条）" required>
            <a-textarea
              v-model:value="createForm.dslText"
              :rows="8"
              placeholder="请输入 DSL 规则，每行一条"
            />
          </a-form-item>
        </a-form>

        <div class="modal-actions">
          <a-space>
            <a-button @click="handleCloseCreateModal">取消</a-button>
            <a-button type="primary" :loading="createSaving" @click="handleCreate">创建</a-button>
          </a-space>
        </div>
      </div>
    </a-modal>

    <a-modal
      v-model:open="detailModalVisible"
      title="指纹详情"
      width="760px"
      :footer="null"
      :body-style="{ padding: '18px 22px' }"
      @cancel="handleCloseDetailModal"
      centered
    >
      <div class="fingerprint-detail-modal">
        <a-spin v-if="detailLoading" size="large" />

        <template v-else-if="detailData">
          <div class="detail-header">
            <div class="detail-title">{{ detailForm.name || detailData.name || '未命名指纹' }}</div>
            <a-space class="detail-action-group" size="middle">
              <a-popconfirm
                title="确认删除该指纹？"
                ok-text="确认"
                cancel-text="取消"
                @confirm="handleDeleteDetail"
              >
                <a-button class="detail-action-btn" danger :loading="detailDeleting">删除</a-button>
              </a-popconfirm>
              <a-button class="detail-action-btn" type="primary" :loading="detailSaving" @click="handleSaveDetail">保存修改</a-button>
            </a-space>
          </div>

          <a-descriptions bordered :column="1" size="small" class="detail-descriptions">
            <a-descriptions-item label="ID">{{ detailData.id }}</a-descriptions-item>
            <a-descriptions-item label="最后修改时间">
              <span>{{ formatDateTime(detailData.updated_at) }}</span>
            </a-descriptions-item>
            <a-descriptions-item label="创建时间">{{ formatDateTime(detailData.created_at) }}</a-descriptions-item>
            <a-descriptions-item label="Tags">
              <a-input
                v-model:value="detailForm.tagsText"
                allow-clear
                class="detail-edit-input"
                placeholder="例如：web, nginx"
              />
            </a-descriptions-item>
            <a-descriptions-item label="Path">
              <a-textarea
                v-model:value="detailForm.pathText"
                :rows="2"
                class="detail-edit-textarea detail-path-editor"
                placeholder="每行一个 path，例如 /admin 或 /login"
              />
            </a-descriptions-item>
          </a-descriptions>

          <div class="detail-form-wrap">
            <a-form layout="vertical">
              <a-form-item label="指纹名称">
                <a-input v-model:value="detailForm.name" allow-clear />
              </a-form-item>

              <a-form-item label="DSL 规则（每行一条）">
                <a-textarea
                  v-model:value="detailForm.dslText"
                  :rows="8"
                  placeholder="请输入 DSL 规则，每行一条"
                />
              </a-form-item>
            </a-form>
          </div>
        </template>

        <div v-else class="detail-empty">未找到该指纹</div>
      </div>
    </a-modal>
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { message } from 'ant-design-vue';
import { ClockCircleOutlined, DeleteOutlined, DownloadOutlined, PlusOutlined, UploadOutlined } from '@ant-design/icons-vue';
import { useTableSelection } from '@/composables/useTableSelection';
import { useTagDisplay } from '@/composables/useTagDisplay';
import PageContainer from '@/components/PageContainer.vue';
import CyberCard from '@/components/CyberCard.vue';
import { createFingerprint, deleteFingerprint, getFingerprintDetail, listFingerprints, updateFingerprint } from '@/api/fingerprint';
import { exportFingerprints, importFingerprints } from '@/api/transfer';
import { formatDateTimeLocale as formatDateTime } from '@/utils/date';
import { downloadBlob, resolveDownloadFilename } from '@/utils/download';
import { getErrorMessage } from '@/utils/error';
import { toRecord } from '@/utils/object';
import { useResizableTableColumns } from '@/utils/tableResizable';
import { createTablePagination } from '@/utils/tableState';
import { splitCommaValues, splitNonEmptyLines } from '@/utils/text';
import type { Fingerprint } from '@/types/api';

interface FingerprintEditForm {
  name: string;
  tagsText: string;
  pathText: string;
  dslText: string;
}

interface FingerprintCreateForm {
  name: string;
  tagsText: string;
  pathText: string;
  dslText: string;
}

interface FingerprintTimelineItem {
  id: string;
  name: string;
  timeText: string;
  tagCount: number;
  timestamp: number;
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

interface TableSorterChange {
  order?: string;
  columnKey?: string;
}

const loading = ref(false);
const exportLoading = ref(false);
const importLoading = ref(false);
const batchDeleting = ref(false);
const createModalVisible = ref(false);
const createSaving = ref(false);
const keyword = ref('');
const sortField = ref('');
const sortOrder = ref('');
const data = ref<Fingerprint[]>([]);
const { selectedRowKeys, rowSelection, clearSelection } = useTableSelection();

const detailModalVisible = ref(false);
const detailLoading = ref(false);
const detailSaving = ref(false);
const detailDeleting = ref(false);
const detailData = ref<Fingerprint | null>(null);

const detailForm = reactive<FingerprintEditForm>({
  name: '',
  tagsText: '',
  pathText: '',
  dslText: '',
});

const createForm = reactive<FingerprintCreateForm>({
  name: '',
  tagsText: '',
  pathText: '',
  dslText: '',
});

const pagination = ref(createTablePagination());

const columns = computed(() => [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 92 },
  { title: '指纹名称', key: 'name', width: 150 },
  { title: 'Tags', key: 'tags', width: 130 },
  { title: 'Path', key: 'path', width: 150 },
  { title: '规则预览 (DSL)', key: 'dsl', width: 220 },
  {
    title: '最后修改时间',
    dataIndex: 'updated_at',
    key: 'updated_at',
    width: 148,
    sorter: true,
    sortDirections: ['descend', 'ascend'],
    sortOrder: sortField.value === 'updated_at' ? (sortOrder.value || null) : null,
  },
]);
const { tableColumns, handleResizeColumn } = useResizableTableColumns(columns);

const getRowKey = (record: Fingerprint) => record.id;
const tablePageTransitionKey = computed(() =>
  `${pagination.value.current}-${pagination.value.pageSize}`
);

const tagDisplayLimit = 2;
const timelineDisplayLimit = 16;
const { getVisibleTags, getHiddenTagCount, getTagTooltip } = useTagDisplay(tagDisplayLimit);

const normalizeTagList = (value: unknown): string[] => {
  if (Array.isArray(value)) {
    return value
      .map((item) => String(item ?? '').trim())
      .filter((item) => item.length > 0);
  }
  if (typeof value === 'string') {
    return splitCommaValues(value);
  }
  return [];
};

const normalizePathList = (value: unknown): string[] => {
  if (Array.isArray(value)) {
    return value
      .map((item) => String(item ?? '').trim())
      .filter((item) => item.length > 0);
  }
  if (typeof value === 'string') {
    const raw = value.trim();
    if (!raw) return [];
    const lines = splitNonEmptyLines(raw);
    return lines.length > 1 ? lines : splitCommaValues(raw);
  }
  return [];
};

const normalizeDslValue = (value: unknown): string[] => {
  if (!Array.isArray(value)) return [];
  const lines: string[] = [];

  value.forEach((item) => {
    if (typeof item === 'string') {
      const trimmed = item.trim();
      if (trimmed) lines.push(trimmed);
      return;
    }
    if (item && typeof item === 'object') {
      const obj = toRecord(item);
      const candidates = [obj.dsl, obj.expr, obj.expression, obj.rule, obj.match];
      candidates.forEach((candidate) => {
        if (typeof candidate === 'string' && candidate.trim()) {
          lines.push(candidate.trim());
        } else if (Array.isArray(candidate)) {
          candidate.forEach((line) => {
            if (typeof line === 'string' && line.trim()) lines.push(line.trim());
          });
        }
      });
    }
  });

  return lines;
};

const normalizeFingerprint = (raw: unknown): Fingerprint => {
  const payload = toRecord(raw);
  const metadata = toRecord(payload.metadata);
  const dsl = normalizeDslValue(payload.dsl);
  const path = normalizePathList(payload.path ?? payload.PATH);

  return {
    id: String(payload.id ?? ''),
    name: String(payload.name ?? ''),
    tags: normalizeTagList(payload.tags ?? payload.tag_list ?? metadata.tags),
    path,
    dsl,
    condition: typeof payload.condition === 'string' ? payload.condition : undefined,
    created_at: String(payload.created_at ?? ''),
    updated_at: String(payload.updated_at ?? ''),
  };
};

const parseFingerprintList = (res: unknown) => {
  const root = toRecord(res);
  const payload = toRecord(root.data ?? root);
  const items = Array.isArray(payload.items)
    ? payload.items
    : Array.isArray(payload.data)
      ? payload.data
      : [];
  const normalizedItems = items.map((item: unknown) => normalizeFingerprint(item));
  const total = Number(payload.total ?? payload.count ?? normalizedItems.length);
  return { items: normalizedItems, total };
};

const formatId = (id?: string) => {
  if (!id) return '-';
  return id.length > 8 ? `${id.slice(0, 8)}...` : id;
};

const formatFingerprintName = (name?: string) => {
  if (!name) return '-';
  return name.length > 20 ? `${name.slice(0, 20)}...` : name;
};

const latestUpdatedAtDisplay = computed(() => {
  if (!data.value.length) return '-';
  const latestMs = data.value.reduce((max, item) => {
    const ms = item.updated_at ? new Date(item.updated_at).getTime() : 0;
    return ms > max ? ms : max;
  }, 0);
  if (!latestMs) return '-';
  return formatDateTime(new Date(latestMs).toISOString());
});

const fingerprintTimelineItems = computed<FingerprintTimelineItem[]>(() => {
  const items = data.value.map((item) => {
    const updatedAtMs = item.updated_at ? new Date(item.updated_at).getTime() : 0;
    const createdAtMs = item.created_at ? new Date(item.created_at).getTime() : 0;
    const timestamp = updatedAtMs || createdAtMs;
    const timeText = timestamp ? formatDateTime(new Date(timestamp).toISOString()) : '-';
    return {
      id: item.id,
      name: item.name || '未命名指纹',
      timeText,
      tagCount: item.tags?.length || 0,
      timestamp,
    };
  });

  return items
    .sort((left, right) => right.timestamp - left.timestamp)
    .slice(0, timelineDisplayLimit);
});

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listFingerprints({
      page: pagination.value.current,
      page_size: pagination.value.pageSize,
      keyword: keyword.value.trim(),
      sort_field: sortField.value || undefined,
      sort_order: sortOrder.value || undefined,
    });
    const parsed = parseFingerprintList(res);
    let nextItems = parsed.items;
    if (sortField.value === 'updated_at' && sortOrder.value) {
      nextItems = [...nextItems].sort((left, right) => {
        const leftTime = left.updated_at ? new Date(left.updated_at).getTime() : 0;
        const rightTime = right.updated_at ? new Date(right.updated_at).getTime() : 0;
        return sortOrder.value === 'ascend' ? leftTime - rightTime : rightTime - leftTime;
      });
    }
    data.value = nextItems;
    pagination.value.total = parsed.total;
  } catch (error) {
    console.error('Failed to fetch fingerprints', error);
    message.error('获取指纹列表失败');
  } finally {
    loading.value = false;
  }
};

const handleTableChange = (
  pag: TablePaginationChange,
  _filters: unknown,
  sorter: TableSorterChange | TableSorterChange[],
) => {
  pagination.value.current = pag.current;
  pagination.value.pageSize = pag.pageSize;
  const sortInfo = Array.isArray(sorter) ? sorter[0] : sorter;
  if (sortInfo?.order) {
    sortField.value = sortInfo.columnKey === 'updated_at' ? 'updated_at' : '';
    sortOrder.value = sortInfo.order;
  } else {
    sortField.value = '';
    sortOrder.value = '';
  }
  fetchData();
};

const handleSearch = () => {
  pagination.value.current = 1;
  fetchData();
};

const truncateText = (value: string, limit = 120) => {
  if (!value) return '-';
  if (value.length <= limit) return value;
  return `${value.slice(0, limit)}...`;
};

const formatPathPreview = (paths?: string[]) => {
  if (!paths?.length) return '-';
  return paths.join(', ');
};

const formatPathTooltip = (paths?: string[]) => {
  if (!paths?.length) return '-';
  return paths.join('\n');
};

const handleExport = async () => {
  exportLoading.value = true;
  try {
    const response = await exportFingerprints(keyword.value);
    const blob = response.data;
    const fallback = `fingerprints-export-${new Date().toISOString().slice(0, 10)}.json`;
    const fileName = resolveDownloadFilename(response.headers as Record<string, unknown>, fallback);
    downloadBlob(blob, fileName);
    message.success('导出成功');
  } catch (error: unknown) {
    console.error('Export fingerprints failed', error);
    message.error(getErrorMessage(error, '导出失败'));
  } finally {
    exportLoading.value = false;
  }
};

const handleImportFingerprints = async (options: UploadRequestOptions) => {
  const file = options.file;
  if (!file) {
    message.error('未获取到导入文件');
    options.onError?.(new Error('file is required'));
    return;
  }

  const filename = file.name.toLowerCase();
  if (!filename.endsWith('.yaml') && !filename.endsWith('.yml')) {
    message.warning('指纹导入仅支持 .yaml 或 .yml 文件');
    options.onError?.(new Error('invalid file type'));
    return;
  }

  const formData = new FormData();
  formData.append('file', file);

  importLoading.value = true;
  try {
    const res = await importFingerprints(formData);
    message.success('导入成功');
    options.onSuccess?.(res);
    pagination.value.current = 1;
    await fetchData();
  } catch (error: unknown) {
    console.error('Import fingerprints failed', error);
    message.error(getErrorMessage(error, '导入失败'));
    options.onError?.(new Error(getErrorMessage(error, '导入失败')));
  } finally {
    importLoading.value = false;
  }
};

const resetCreateForm = () => {
  createForm.name = '';
  createForm.tagsText = '';
  createForm.pathText = '';
  createForm.dslText = '';
};

const handleOpenCreateModal = () => {
  resetCreateForm();
  createModalVisible.value = true;
};

const handleCloseCreateModal = () => {
  createModalVisible.value = false;
  createSaving.value = false;
};

const handleCreate = async () => {
  const name = createForm.name.trim();
  const dsl = splitNonEmptyLines(createForm.dslText);
  const tags = splitCommaValues(createForm.tagsText);
  const path = splitNonEmptyLines(createForm.pathText);

  if (!name) {
    message.warning('指纹名称不能为空');
    return;
  }
  if (!dsl.length) {
    message.warning('请至少填写一条 DSL 规则');
    return;
  }

  createSaving.value = true;
  try {
    await createFingerprint({
      name,
      dsl,
      tags: tags.length ? tags : undefined,
      path: path.length ? path : undefined,
    });
    message.success('新增指纹成功');
    createModalVisible.value = false;
    await fetchData();
  } catch (error: unknown) {
    console.error('Create fingerprint failed', error);
    message.error(getErrorMessage(error, '新增失败'));
  } finally {
    createSaving.value = false;
  }
};

const handleBatchDelete = async () => {
  if (!selectedRowKeys.value.length) {
    message.warning('请先勾选要删除的指纹');
    return;
  }

  batchDeleting.value = true;
  try {
    const ids = [...selectedRowKeys.value];
    const results = await Promise.allSettled(ids.map((id) => deleteFingerprint(id)));
    const successCount = results.filter((item) => item.status === 'fulfilled').length;
    const failCount = results.length - successCount;

    if (successCount > 0) {
      message.success(`已删除 ${successCount} 条指纹`);
    }
    if (failCount > 0) {
      message.warning(`${failCount} 条删除失败，请重试`);
    }

    selectedRowKeys.value = [];
    await fetchData();
  } catch (error: unknown) {
    console.error('Batch delete fingerprints failed', error);
    message.error(getErrorMessage(error, '批量删除失败'));
  } finally {
    batchDeleting.value = false;
  }
};

const loadDetailById = async (id: string) => {
  const res = await getFingerprintDetail(id);
  detailData.value = normalizeFingerprint(res);
};

const applyDetailForm = () => {
  if (!detailData.value) return;
  detailForm.name = detailData.value.name || '';
  detailForm.tagsText = (detailData.value.tags || []).join(', ');
  detailForm.pathText = (detailData.value.path || []).join('\n');
  detailForm.dslText = (detailData.value.dsl || []).join('\n');
};

const handleOpenDetail = async (record: Pick<Fingerprint, 'id'>) => {
  if (!record?.id) {
    message.error('无效的指纹 ID');
    return;
  }

  detailModalVisible.value = true;
  detailLoading.value = true;
  detailData.value = null;

  try {
    await loadDetailById(record.id);
    applyDetailForm();
  } catch (error: unknown) {
    console.error('Failed to fetch fingerprint detail', error);
    message.error(getErrorMessage(error, '获取指纹详情失败'));
  } finally {
    detailLoading.value = false;
  }
};

const handleOpenDetailById = (id: string) => {
  if (!id) return;
  void handleOpenDetail({ id });
};

const handleSaveDetail = async () => {
  if (!detailData.value?.id) return;

  const name = detailForm.name.trim();
  const tags = splitCommaValues(detailForm.tagsText);
  const path = splitNonEmptyLines(detailForm.pathText);
  const dsl = splitNonEmptyLines(detailForm.dslText);

  if (!name) {
    message.warning('指纹名称不能为空');
    return;
  }
  if (!dsl.length) {
    message.warning('请至少填写一条 DSL 规则');
    return;
  }

  detailSaving.value = true;
  try {
    await updateFingerprint(detailData.value.id, { name, tags, path, dsl });
    message.success('指纹更新成功');
    detailLoading.value = true;
    await loadDetailById(detailData.value.id);
    applyDetailForm();
    await fetchData();
  } catch (error: unknown) {
    console.error('Failed to update fingerprint', error);
    message.error(getErrorMessage(error, '更新失败'));
  } finally {
    detailSaving.value = false;
    detailLoading.value = false;
  }
};

const handleDeleteDetail = async () => {
  if (!detailData.value?.id) return;
  const currentId = detailData.value.id;
  detailDeleting.value = true;
  try {
    await deleteFingerprint(currentId);
    message.success('删除成功');
    detailModalVisible.value = false;
    detailData.value = null;
    selectedRowKeys.value = selectedRowKeys.value.filter((item) => item !== currentId);
    await fetchData();
  } catch (error: unknown) {
    console.error('Delete fingerprint detail failed', error);
    message.error(getErrorMessage(error, '删除失败'));
  } finally {
    detailDeleting.value = false;
  }
};

const handleCloseDetailModal = () => {
  detailSaving.value = false;
  detailDeleting.value = false;
};

onMounted(() => {
  fetchData();
});
</script>

<style lang="scss" scoped>
.fingerprint-layout {
  display: flex;
  gap: 20px;
  height: 100%;
  align-items: flex-start;

  .fingerprint-main-content {
    flex: 1;
    min-width: 0;
  }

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
        min-width: 300px;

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

      .latest-update-bar {
        display: inline-flex;
        align-items: center;
        gap: 8px;
        width: fit-content;
        padding: 6px 10px;
        border: 1px solid #dbe6f5;
        background: #f5faff;
        font-size: 12px;
        color: $text-color-secondary;

        .label {
          font-weight: 500;
        }

        .value {
          color: $text-color;
          font-weight: 600;
        }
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
      :deep(.ant-table-cell) {
        padding: 6px 8px !important;
      }

      .id-cell {
        display: inline-block;
        max-width: 100%;
        font-family: 'Monaco', monospace;
        font-size: 12px;
        color: $text-color-secondary;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      .fingerprint-name {
        display: inline-block;
        max-width: 100%;
        color: #3182ce;
        font-weight: 500;
        cursor: pointer;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;

        &:hover {
          text-decoration: underline;
          color: #2b6cb0;
        }
      }

      .dsl-preview-wrap {
        display: flex;
        align-items: flex-start;
        gap: 6px;
        min-width: 0;
      }

      .table-tags {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 6px;
        min-height: 24px;
      }

      .path-preview {
        display: -webkit-box;
        max-width: 100%;
        font-family: 'Monaco', monospace;
        font-size: 12px;
        color: $text-color-secondary;
        white-space: normal;
        word-break: break-all;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      .dsl-preview {
        display: -webkit-box;
        max-width: 100%;
        font-family: 'Monaco', monospace;
        font-size: 12px;
        color: $text-color-secondary;
        white-space: normal;
        word-break: break-all;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      :deep(.ant-btn-link) {
        padding-inline: 0;
        height: auto;
        transition: color 0.2s ease;
      }

      :deep(.ant-tag) {
        margin-inline-end: 0;
        margin-bottom: 0;
      }

      :deep(.ant-space) {
        gap: 8px !important;
      }

      :deep(.ant-space-item) {
        display: inline-flex;
        align-items: center;
      }

      :deep(.ant-popover-open .ant-btn-link) {
        color: inherit;
      }

      :deep(.ant-table-pagination.ant-pagination) {
        margin: 10px 12px 12px !important;
        padding-inline-end: 8px;
      }

      :deep(.ant-table-pagination.ant-pagination.ant-table-pagination-right) {
        margin-right: 12px !important;
      }

      :deep(.ant-pagination-options-size-changer.ant-select .ant-select-selector) {
        padding-inline: 10px 28px !important;
      }
    }
  }

  .timeline-sidebar {
    order: -1;
    width: 286px;
    flex-shrink: 0;
    position: sticky;
    top: 12px;

    .timeline-card {
      border-color: rgba($primary-color, 0.24);

      :deep(.card-header) {
        background: linear-gradient(90deg, rgba($primary-color, 0.1), rgba($primary-color, 0.03));
        border-bottom-color: rgba($primary-color, 0.16);
      }

      :deep(.card-body) {
        padding: 12px 12px 10px;
      }

      .timeline-summary {
        margin-bottom: 10px;
        padding: 6px 8px;
        border-radius: 4px;
        border: 1px solid rgba($primary-color, 0.2);
        background: rgba($primary-color, 0.06);
        font-size: 12px;
        color: $text-color-secondary;
      }

      .timeline-wrap {
        max-height: calc(100vh - 240px);
        overflow: auto;
        padding-right: 2px;

        &::-webkit-scrollbar {
          width: 6px;
        }

        &::-webkit-scrollbar-track {
          background: transparent;
        }

        &::-webkit-scrollbar-thumb {
          background: rgba($primary-color, 0.24);
          border-radius: 999px;
        }
      }

      .fingerprint-timeline {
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
        border: 1px solid rgba($primary-color, 0.16);
        border-radius: 8px;
        padding: 8px 10px;
        background: rgba(#ffffff, 0.72);
        cursor: pointer;
        transition: border-color 0.2s ease, background-color 0.2s ease, transform 0.2s ease;

        &:hover {
          border-color: rgba($primary-color, 0.34);
          background: rgba($primary-color, 0.08);
          transform: translateX(1px);
        }

        &.timeline-item--active {
          border-color: rgba($primary-color, 0.42);
          background: linear-gradient(90deg, rgba($primary-color, 0.14), rgba($primary-color, 0.06));
          box-shadow: inset 0 0 0 1px rgba($primary-color, 0.06);
        }
      }

      .timeline-item-title {
        font-size: 13px;
        font-weight: 600;
        color: $text-color;
        line-height: 1.35;
        word-break: break-word;
      }

      .timeline-item-meta {
        margin-top: 4px;
        font-size: 12px;
        color: $text-color-secondary;
      }

      .timeline-item-extra {
        margin-top: 6px;
        display: inline-flex;
        gap: 10px;
        font-size: 12px;
        color: $primary-600;
      }
    }
  }
}

.fingerprint-detail-modal {
  display: flex;
  flex-direction: column;
  gap: 12px;

  .detail-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;

    .detail-action-group {
      display: inline-flex;
      align-items: center;
      gap: 10px;
    }

    .detail-action-btn {
      min-width: 92px;
      height: 34px;
      padding-inline: 14px;
      font-size: 13px;
      line-height: 1;
    }
  }

  .detail-title {
    font-size: 18px;
    font-weight: 600;
    color: $text-color;
    word-break: break-word;
  }

  .detail-descriptions {
    :deep(.ant-descriptions-item-content) {
      word-break: break-word;
      vertical-align: top;
      padding: 8px 10px;
    }

    :deep(.ant-input),
    :deep(.ant-input-affix-wrapper),
    :deep(.ant-input-affix-wrapper .ant-input) {
      cursor: text;
      color: $text-color;
      background: #ffffff;
      font-size: 14px;
      line-height: 1.6;
    }

    :deep(.detail-edit-input.ant-input),
    :deep(.detail-edit-input.ant-input-affix-wrapper),
    :deep(.detail-edit-textarea.ant-input) {
      border-color: #dbe6f5;
      box-shadow: none;
    }

    :deep(.detail-edit-input.ant-input:hover),
    :deep(.detail-edit-input.ant-input-affix-wrapper:hover),
    :deep(.detail-edit-input.ant-input-affix-wrapper-focused),
    :deep(.detail-edit-textarea.ant-input:hover),
    :deep(.detail-edit-input.ant-input:focus),
    :deep(.detail-edit-textarea.ant-input:focus) {
      border-color: rgba($primary-color, 0.58);
      box-shadow: 0 0 0 2px rgba($primary-color, 0.08);
    }
  }

  .detail-edit-textarea {
    min-height: 64px;
    font-family: 'Monaco', monospace;
    font-size: 14px;
    line-height: 1.6;
    resize: vertical;
  }

  .detail-form-wrap {
    :deep(.ant-form-item) {
      margin-bottom: 10px;
    }
  }

  .detail-empty {
    text-align: center;
    color: $text-color-secondary;
    padding: 24px 0;
  }
}

.fingerprint-create-modal {
  .modal-actions {
    display: flex;
    justify-content: flex-end;
  }

  :deep(.ant-form-item) {
    margin-bottom: 10px;
  }
}

.table-page-fade-enter-active,
.table-page-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.table-page-fade-enter-from,
.table-page-fade-leave-to {
  opacity: 0;
  transform: translateY(4px);
}

@media (max-width: 1200px) {
  .fingerprint-layout {
    flex-direction: column;

    .fingerprint-main-content {
      width: 100%;
    }

    .timeline-sidebar {
      width: 100%;
      position: static;

      .timeline-card {
        .timeline-wrap {
          max-height: 280px;
        }
      }
    }

    .table-card {
      .table-header-toolbar {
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
</style>
