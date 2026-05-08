<template>
  <PageContainer>
    <div class="task-layout">
      <CyberCard class="task-table-card" :body-style="{ padding: 0 }">
        <div class="table-header-toolbar">
          <div class="toolbar-top">
            <div class="toolbar-title">
              <div class="title-main">扫描任务</div>
              <div class="title-sub">统一任务入口，支持目标输入、模块化参数配置与任务状态跟踪</div>
            </div>
            <div class="toolbar-right">
              <a-select
                v-model:value="statusFilter"
                class="status-select"
                :options="statusFilterOptions"
                :getPopupContainer="getToolbarPopupContainer"
                popupClassName="task-filter-dropdown"
                dropdownClassName="task-filter-dropdown"
                :dropdownAlign="selectDropdownAlign"
                placement="bottomLeft"
              />
              <a-input
                v-model:value="keyword"
                allow-clear
                placeholder="搜索任务名称 / 目标 / 模块"
                class="keyword-input"
                @pressEnter="handleSearch"
              />
              <a-button type="primary" @click="handleSearch">
                <template #icon><search-outlined /></template>
                搜索
              </a-button>
              <a-button @click="handleReset">
                <template #icon><reload-outlined /></template>
                重置
              </a-button>
              <a-button type="primary" ghost @click="handleOpenCreateModal">
                <template #icon><plus-outlined /></template>
                新建任务
              </a-button>
            </div>
          </div>

          <div class="stats-row">
            <div class="stats-item">
              <span class="label">总任务</span>
              <span class="value">{{ taskStats.total }}</span>
            </div>
            <div class="stats-item running">
              <span class="label">运行中</span>
              <span class="value">{{ taskStats.running }}</span>
            </div>
            <div class="stats-item completed">
              <span class="label">已完成</span>
              <span class="value">{{ taskStats.completed }}</span>
            </div>
            <div class="stats-item failed">
              <span class="label">失败</span>
              <span class="value">{{ taskStats.failed }}</span>
            </div>
          </div>
        </div>

        <a-table
          :columns="tableColumns"
          :data-source="filteredData"
          :row-key="getRowKey"
          :loading="loading"
          @resizeColumn="handleResizeColumn"
          size="middle"
          class="cyber-table"
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'module'">
              <div class="module-cell">
                <div class="module-list">
                  <span
                    v-for="module in record.modules"
                    :key="`${record.id}-${module}`"
                    class="module-chip"
                    :class="module"
                  >
                    <radar-chart-outlined v-if="module === 'poc'" />
                    <scan-outlined v-else-if="module === 'fingerprint'" />
                    <folder-open-outlined v-else />
                    {{ getModuleText(module) }}
                  </span>
                </div>
                <div class="module-desc">{{ record.optionsSummary || '-' }}</div>
              </div>
            </template>

            <template v-else-if="column.key === 'target'">
              <div class="target-cell">
                <code class="target-preview">{{ formatTargetPreview(record.target) }}</code>
                <span class="target-count">{{ countTargets(record.target) }} 个目标</span>
              </div>
            </template>

            <template v-else-if="column.key === 'status'">
              <a-badge :status="getStatusBadge(record.status)" :text="getStatusText(record.status)" />
            </template>

            <template v-else-if="column.key === 'result'">
              <span :class="['result-text', record.status]">
                {{ record.result || (record.status === 'running' ? '正在分析...' : '-') }}
              </span>
            </template>

            <template v-else-if="column.key === 'action'">
              <a-space>
                <a class="action-btn" @click="handleViewReport(record)">查看报告</a>
                <a-divider type="vertical" />
                <a
                  class="action-btn delete"
                  :class="{ disabled: record.status !== 'running' && record.status !== 'pending' }"
                  @click="handleStopTask(record)"
                >
                  停止
                </a>
              </a-space>
            </template>
          </template>
        </a-table>
      </CyberCard>
    </div>

    <a-modal
      v-model:open="createModalVisible"
      title="新建扫描任务"
      :confirm-loading="creating"
      width="920px"
      ok-text="创建任务"
      cancel-text="取消"
      @ok="handleCreateTask"
      centered
    >
      <div class="task-create-modal">
        <a-form layout="vertical" class="task-create-form">
          <div class="create-form-layout">
            <div class="create-form-left">
              <a-form-item label="任务名称" required>
                <a-input
                  v-model:value="createForm.taskName"
                  allow-clear
                  placeholder="例如：外网资产夜间巡检"
                />
              </a-form-item>

              <a-form-item label="扫描目标" required>
                <a-textarea
                  v-model:value="createForm.targetsText"
                  :rows="13"
                  placeholder="支持批量输入，每行一个目标，例如 https://example.com"
                />
                <div class="field-tip">已识别 {{ createTargetCount }} 个目标</div>
              </a-form-item>
            </div>

            <div class="create-form-right">
              <a-form-item label="扫描模块" required>
                <div class="module-stack">
                  <div class="module-block">
                    <div class="module-header">
                      <a-checkbox v-model:checked="createForm.modules.fingerprint">指纹扫描</a-checkbox>
                      <span class="module-hint">主动探测、shiro主动探测、404探测</span>
                    </div>
                    <div v-if="createForm.modules.fingerprint" class="module-body">
                      <div class="switch-grid">
                        <a-form-item label="主动探测" class="compact-item">
                          <a-checkbox class="toggle-check" v-model:checked="createForm.fingerprint.activeProbe" />
                        </a-form-item>
                        <a-form-item label="Shiro主动探测" class="compact-item">
                          <a-checkbox class="toggle-check" v-model:checked="createForm.fingerprint.shiroProbe" />
                        </a-form-item>
                        <a-form-item label="404探测" class="compact-item">
                          <a-checkbox class="toggle-check" v-model:checked="createForm.fingerprint.probe404" />
                        </a-form-item>
                      </div>
                    </div>
                  </div>

                  <div class="module-block">
                    <div class="module-header">
                      <a-checkbox v-model:checked="createForm.modules.directory">目录扫描</a-checkbox>
                      <span class="module-hint">状态码过滤、无效页面过滤、递归层级、存活检测</span>
                    </div>
                    <div v-if="createForm.modules.directory" class="module-body">
                      <div class="config-grid">
                        <a-form-item label="状态码过滤" class="compact-item">
                          <a-input
                            v-model:value="createForm.directory.statusCodesText"
                            placeholder="例如：200,301,302"
                          />
                        </a-form-item>
                        <a-form-item label="递归层级" class="compact-item">
                          <a-input-number
                            v-model:value="createForm.directory.recursionDepth"
                            :min="1"
                            :max="10"
                            style="width: 100%"
                          />
                        </a-form-item>
                      </div>
                      <div class="switch-grid two-columns">
                        <a-form-item label="无效页面过滤" class="compact-item">
                          <a-checkbox class="toggle-check" v-model:checked="createForm.directory.filterInvalidPage" />
                        </a-form-item>
                        <a-form-item label="存活检测" class="compact-item">
                          <a-checkbox class="toggle-check" v-model:checked="createForm.directory.livenessDetection" />
                        </a-form-item>
                      </div>
                    </div>
                  </div>

                  <div class="module-block">
                    <div class="module-header">
                      <a-checkbox v-model:checked="createForm.modules.poc">POC扫描</a-checkbox>
                      <span class="module-hint">支持文件夹、ID、Name筛选与线程配置</span>
                    </div>
                    <div v-if="createForm.modules.poc" class="module-body">
                      <div class="panel-tools">
                        <a-button size="small" @click="handleSyncPocFilters">
                          <template #icon><sync-outlined /></template>
                          同步 POC 页面
                        </a-button>
                      </div>
                      <div class="config-grid">
                        <a-form-item label="文件夹筛选" class="compact-item">
                          <a-select
                            v-model:value="createForm.poc.category"
                            allow-clear
                            placeholder="选择分类文件夹"
                            :getPopupContainer="getModalPopupContainer"
                            popupClassName="task-filter-dropdown"
                            dropdownClassName="task-filter-dropdown"
                            :dropdownAlign="selectDropdownAlign"
                            placement="bottomLeft"
                          >
                            <a-select-option v-for="category in pocCategoryOptions" :key="category" :value="category">
                              {{ category }}
                            </a-select-option>
                          </a-select>
                        </a-form-item>
                        <a-form-item label="线程" class="compact-item">
                          <a-input-number
                            v-model:value="createForm.poc.threads"
                            :min="1"
                            :max="300"
                            style="width: 100%"
                          />
                        </a-form-item>
                      </div>

                      <div class="config-grid">
                        <a-form-item label="ID筛选" class="compact-item">
                          <a-input v-model:value="createForm.poc.idKeyword" allow-clear placeholder="输入 POC ID 关键字" />
                        </a-form-item>
                        <a-form-item label="Name筛选" class="compact-item">
                          <a-input v-model:value="createForm.poc.nameKeyword" allow-clear placeholder="输入 POC 名称关键字" />
                        </a-form-item>
                      </div>
                    </div>
                  </div>
                </div>
              </a-form-item>

              <a-collapse v-model:activeKey="advancedActiveKeys" ghost class="advanced-collapse">
                <a-collapse-panel key="advanced" header="高级配置">
                  <a-form-item label="Proxy代理" class="compact-item">
                    <a-input
                      v-model:value="createForm.advanced.proxy"
                      allow-clear
                      placeholder="例如：http://127.0.0.1:8080 或 socks5://127.0.0.1:1080"
                    />
                  </a-form-item>
                </a-collapse-panel>
              </a-collapse>
            </div>
          </div>
        </a-form>
      </div>
    </a-modal>
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { message, Modal } from 'ant-design-vue';
import {
  FolderOpenOutlined,
  PlusOutlined,
  RadarChartOutlined,
  ReloadOutlined,
  ScanOutlined,
  SearchOutlined,
  SyncOutlined,
} from '@ant-design/icons-vue';
import PageContainer from '@/components/PageContainer.vue';
import CyberCard from '@/components/CyberCard.vue';
import { formatDateTimeLocale as formatDateTime } from '@/utils/date';
import { useResizableTableColumns } from '@/utils/tableResizable';
import { splitCommaValues, splitNonEmptyLines } from '@/utils/text';
import type { ScanModuleType } from '@/types/api';

type TaskStatus = 'pending' | 'running' | 'completed' | 'failed' | 'unknown';
type TaskStatusFilter = 'all' | TaskStatus;

interface TaskRow {
  id: string;
  name: string;
  modules: ScanModuleType[];
  target: string;
  status: TaskStatus;
  result: string;
  optionsSummary: string;
  createdAt: string;
}

interface ModuleSelection {
  fingerprint: boolean;
  directory: boolean;
  poc: boolean;
}

interface FingerprintCreateForm {
  activeProbe: boolean;
  shiroProbe: boolean;
  probe404: boolean;
}

interface DirectoryCreateForm {
  statusCodesText: string;
  filterInvalidPage: boolean;
  recursionDepth: number;
  livenessDetection: boolean;
}

interface PocCreateForm {
  category: string;
  idKeyword: string;
  nameKeyword: string;
  threads: number;
}

interface AdvancedCreateForm {
  proxy: string;
}

interface TaskCreateForm {
  taskName: string;
  targetsText: string;
  modules: ModuleSelection;
  fingerprint: FingerprintCreateForm;
  directory: DirectoryCreateForm;
  poc: PocCreateForm;
  advanced: AdvancedCreateForm;
}

const DEFAULT_POC_CATEGORY_OPTIONS = [
  'web/cms',
  'web/framework',
  'middleware/shiro',
  'panel',
  'xss',
  'exposure',
];

const loading = ref(false);
const creating = ref(false);
const createModalVisible = ref(false);
const statusFilter = ref<TaskStatusFilter>('all');
const keyword = ref('');
const data = ref<TaskRow[]>([]);
const advancedActiveKeys = ref<string[]>([]);
const pocCategoryOptions = ref<string[]>([...DEFAULT_POC_CATEGORY_OPTIONS]);

const createForm = reactive<TaskCreateForm>({
  taskName: '',
  targetsText: '',
  modules: {
    fingerprint: true,
    directory: false,
    poc: false,
  },
  fingerprint: {
    activeProbe: true,
    shiroProbe: false,
    probe404: true,
  },
  directory: {
    statusCodesText: '200,301,302',
    filterInvalidPage: true,
    recursionDepth: 2,
    livenessDetection: true,
  },
  poc: {
    category: '',
    idKeyword: '',
    nameKeyword: '',
    threads: 30,
  },
  advanced: {
    proxy: '',
  },
});

const columns = computed(() => [
  { title: '任务名称', dataIndex: 'name', key: 'name', width: 180 },
  { title: '扫描模块', key: 'module', width: 300 },
  { title: '扫描目标', key: 'target' },
  { title: '状态', key: 'status', width: 120 },
  { title: '结果摘要', key: 'result', width: 220 },
  { title: '创建时间', dataIndex: 'createdAt', key: 'createdAt', width: 176 },
  { title: '操作', key: 'action', width: 140, align: 'right' },
]);
const { tableColumns, handleResizeColumn } = useResizableTableColumns(columns);

const statusFilterOptions = [
  { label: '全部状态', value: 'all' },
  { label: '排队中', value: 'pending' },
  { label: '运行中', value: 'running' },
  { label: '已完成', value: 'completed' },
  { label: '失败', value: 'failed' },
];

const selectDropdownAlign = {
  overflow: {
    adjustX: false,
    adjustY: false,
  },
};

const getRowKey = (record: TaskRow) => record.id;

const filteredData = computed(() => {
  const nextKeyword = keyword.value.trim().toLowerCase();
  return data.value.filter((item) => {
    if (statusFilter.value !== 'all' && item.status !== statusFilter.value) {
      return false;
    }
    if (!nextKeyword) return true;
    return [item.name, item.target, item.modules.join(','), item.optionsSummary]
      .some((value) => String(value || '').toLowerCase().includes(nextKeyword));
  });
});

const taskStats = computed(() => ({
  total: data.value.length,
  running: data.value.filter((item) => item.status === 'running').length,
  completed: data.value.filter((item) => item.status === 'completed').length,
  failed: data.value.filter((item) => item.status === 'failed').length,
}));

const createTargetCount = computed(() => splitNonEmptyLines(createForm.targetsText).length);

const STATUS_BADGE_MAP: Record<TaskStatus, 'success' | 'processing' | 'error' | 'default'> = {
  completed: 'success',
  running: 'processing',
  failed: 'error',
  pending: 'default',
  unknown: 'default',
};

const STATUS_TEXT_MAP: Record<TaskStatus, string> = {
  completed: '已完成',
  running: '运行中',
  failed: '失败',
  pending: '排队中',
  unknown: '未知',
};

const getStatusBadge = (status: TaskStatus) => STATUS_BADGE_MAP[status] || 'default';

const getStatusText = (status: TaskStatus) => STATUS_TEXT_MAP[status] || status;

const getModuleText = (module: ScanModuleType) => {
  if (module === 'poc') return 'POC扫描';
  if (module === 'directory') return '目录扫描';
  return '指纹扫描';
};

const getToolbarPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.table-header-toolbar') as HTMLElement
    || triggerNode.closest('.ant-form-item-control-input-content') as HTMLElement
    || triggerNode.parentElement as HTMLElement
    || document.body;
};

const getModalPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.task-create-modal') as HTMLElement
    || triggerNode.closest('.ant-modal-content') as HTMLElement
    || triggerNode.parentElement as HTMLElement
    || document.body;
};

const countTargets = (target: string) => splitNonEmptyLines(target).length;

const formatTargetPreview = (target: string) => {
  const targets = splitNonEmptyLines(target);
  if (!targets.length) return '-';
  if (targets.length === 1) return targets[0];
  return `${targets[0]} +${targets.length - 1}`;
};

const resetCreateForm = () => {
  createForm.taskName = '';
  createForm.targetsText = '';

  createForm.modules.fingerprint = true;
  createForm.modules.directory = false;
  createForm.modules.poc = false;

  createForm.fingerprint.activeProbe = true;
  createForm.fingerprint.shiroProbe = false;
  createForm.fingerprint.probe404 = true;

  createForm.directory.statusCodesText = '200,301,302';
  createForm.directory.filterInvalidPage = true;
  createForm.directory.recursionDepth = 2;
  createForm.directory.livenessDetection = true;

  createForm.poc.category = '';
  createForm.poc.idKeyword = '';
  createForm.poc.nameKeyword = '';
  createForm.poc.threads = 30;

  createForm.advanced.proxy = '';
  advancedActiveKeys.value = [];
};

const getSelectedModules = (): ScanModuleType[] => {
  const selected: ScanModuleType[] = [];
  if (createForm.modules.fingerprint) selected.push('fingerprint');
  if (createForm.modules.directory) selected.push('directory');
  if (createForm.modules.poc) selected.push('poc');
  return selected;
};

const buildOptionsSummary = (modules: ScanModuleType[]) => {
  const lines: string[] = [];

  if (modules.includes('fingerprint')) {
    const configs: string[] = [];
    if (createForm.fingerprint.activeProbe) configs.push('主动探测');
    if (createForm.fingerprint.shiroProbe) configs.push('Shiro主动探测');
    if (createForm.fingerprint.probe404) configs.push('404探测');
    lines.push(`指纹: ${configs.length ? configs.join('/') : '默认'}`);
  }

  if (modules.includes('directory')) {
    const statusCodes = splitCommaValues(createForm.directory.statusCodesText)
      .map((item) => Number(item))
      .filter((item) => Number.isFinite(item) && item >= 100 && item <= 599);
    lines.push(
      `目录: 状态码${statusCodes.length ? statusCodes.join(',') : '默认'} / 层级${createForm.directory.recursionDepth} / ${createForm.directory.filterInvalidPage ? '无效页过滤' : '不过滤'} / ${createForm.directory.livenessDetection ? '存活检测' : '不检测'}`
    );
  }

  if (modules.includes('poc')) {
    const configs: string[] = [];
    if (createForm.poc.category.trim()) configs.push(`文件夹:${createForm.poc.category.trim()}`);
    if (createForm.poc.idKeyword.trim()) configs.push(`ID:${createForm.poc.idKeyword.trim()}`);
    if (createForm.poc.nameKeyword.trim()) configs.push(`Name:${createForm.poc.nameKeyword.trim()}`);
    configs.push(`线程:${createForm.poc.threads}`);
    lines.push(`POC: ${configs.join(' / ')}`);
  }

  if (createForm.advanced.proxy.trim()) {
    lines.push(`Proxy:${createForm.advanced.proxy.trim()}`);
  }

  return lines.join(' ｜ ');
};

const validateCreateForm = () => {
  if (!createForm.taskName.trim()) {
    message.warning('请输入任务名称');
    return false;
  }

  if (!splitNonEmptyLines(createForm.targetsText).length) {
    message.warning('请至少输入一个扫描目标');
    return false;
  }

  const modules = getSelectedModules();
  if (!modules.length) {
    message.warning('请至少选择一个扫描模块');
    return false;
  }

  if (modules.includes('poc')) {
    const hasPocFilter = Boolean(
      createForm.poc.category.trim()
      || createForm.poc.idKeyword.trim()
      || createForm.poc.nameKeyword.trim()
    );
    if (!hasPocFilter) {
      message.warning('POC扫描请至少配置一个筛选条件（文件夹/ID/Name）');
      return false;
    }
  }

  return true;
};

const handleSearch = () => {
  loading.value = false;
};

const handleReset = () => {
  statusFilter.value = 'all';
  keyword.value = '';
};

const handleOpenCreateModal = () => {
  resetCreateForm();
  createModalVisible.value = true;
};

const handleSyncPocFilters = () => {
  pocCategoryOptions.value = [...DEFAULT_POC_CATEGORY_OPTIONS];
  message.success('已同步 POC 筛选项（UI模式）');
};

const handleCreateTask = async () => {
  if (!validateCreateForm()) return;

  creating.value = true;
  try {
    const taskId = `task-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 7)}`;
    const selectedModules = getSelectedModules();

    data.value = [
      {
        id: taskId,
        name: createForm.taskName.trim(),
        modules: selectedModules,
        target: splitNonEmptyLines(createForm.targetsText).join('\n'),
        status: 'pending',
        result: '',
        optionsSummary: buildOptionsSummary(selectedModules),
        createdAt: formatDateTime(new Date().toISOString()),
      },
      ...data.value,
    ];

    message.success('任务创建成功（UI模式）');
    createModalVisible.value = false;
    resetCreateForm();
  } finally {
    creating.value = false;
  }
};

const handleViewReport = (record: TaskRow) => {
  Modal.info({
    title: `任务报告 - ${record.name}`,
    content: record.result || '暂无结果（UI模式）',
    width: 760,
    okText: '关闭',
  });
};

const handleStopTask = (record: TaskRow) => {
  if (record.status !== 'running' && record.status !== 'pending') {
    return;
  }

  data.value = data.value.map((item) => {
    if (item.id !== record.id) return item;
    return {
      ...item,
      status: 'failed',
      result: '任务已手动停止',
    };
  });

  message.info(`已停止任务 ${record.name}`);
};
</script>

<style lang="scss" scoped>
.task-layout {
  .task-table-card {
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

        .status-select {
          width: 130px;
        }

        .keyword-input {
          width: 280px;
        }
      }

      :deep(.ant-btn-default),
      :deep(.ant-input),
      :deep(.ant-select-selector) {
        background: transparent;
        border-color: rgba($primary-color, 0.38);
        box-shadow: none;
      }

      :deep(.ant-btn-default:hover),
      :deep(.ant-btn-default:focus),
      :deep(.ant-input:hover),
      :deep(.ant-input:focus),
      :deep(.ant-select:hover .ant-select-selector),
      :deep(.ant-select-focused .ant-select-selector) {
        background: transparent;
        border-color: rgba($primary-color, 0.55);
        box-shadow: none;
      }

      .stats-row {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;

        .stats-item {
          min-width: 102px;
          padding: 6px 10px;
          border: 1px solid rgba($primary-color, 0.3);
          background: rgba($primary-color, 0.06);
          display: inline-flex;
          align-items: center;
          gap: 8px;

          .label {
            font-size: 12px;
            color: $text-color-secondary;
          }

          .value {
            font-size: 13px;
            font-weight: 600;
            color: $text-color;
          }
        }

        .stats-item.running {
          border-color: rgba(24, 144, 255, 0.36);
          background: rgba(24, 144, 255, 0.08);
        }

        .stats-item.completed {
          border-color: rgba(82, 196, 26, 0.36);
          background: rgba(82, 196, 26, 0.08);
        }

        .stats-item.failed {
          border-color: rgba(245, 34, 45, 0.34);
          background: rgba(245, 34, 45, 0.08);
        }
      }
    }

    .cyber-table {
      :deep(.ant-table-cell) {
        padding: 6px 8px !important;
      }

      .module-cell {
        display: flex;
        flex-direction: column;
        gap: 4px;

        .module-list {
          display: flex;
          flex-wrap: wrap;
          gap: 6px;
        }

        .module-chip {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          padding: 1px 7px;
          font-size: 12px;
          border: 1px solid rgba(148, 163, 184, 0.34);
          color: #475569;

          &.fingerprint {
            border-color: rgba(37, 99, 235, 0.32);
            color: #1d4ed8;
          }

          &.directory {
            border-color: rgba(13, 148, 136, 0.34);
            color: #0f766e;
          }

          &.poc {
            border-color: rgba(225, 29, 72, 0.34);
            color: #be123c;
          }
        }

        .module-desc {
          font-size: 12px;
          color: $text-color-secondary;
          word-break: break-all;
          line-height: 1.35;
        }
      }

      .target-cell {
        display: flex;
        flex-direction: column;
        gap: 2px;

        .target-preview {
          font-family: 'Monaco', monospace;
          font-size: 12px;
          color: $text-color-secondary;
          word-break: break-all;
        }

        .target-count {
          font-size: 11px;
          color: #64748b;
        }
      }

      .result-text {
        font-size: 12px;
        color: $text-color-secondary;
        word-break: break-word;

        &.completed {
          color: #16a34a;
          font-weight: 600;
        }

        &.failed {
          color: #dc2626;
          font-weight: 500;
        }
      }

      .action-btn {
        font-size: 13px;

        &.delete {
          color: #dc2626;
        }

        &.disabled {
          color: #94a3b8;
          pointer-events: none;
        }

        &:hover {
          opacity: 0.8;
        }
      }
    }
  }
}

.task-create-modal {
  .task-create-form {
    :deep(.ant-form-item) {
      margin-bottom: 10px;
    }

    .field-tip {
      margin-top: 6px;
      font-size: 12px;
      color: $text-color-secondary;
    }

    .create-form-layout {
      display: grid;
      grid-template-columns: minmax(0, 1.02fr) minmax(0, 0.98fr);
      gap: 14px;
      align-items: start;
    }

    .create-form-left,
    .create-form-right {
      min-width: 0;
    }

    .module-stack {
      display: flex;
      flex-direction: column;
      gap: 8px;

      .module-block {
        border: 1px solid rgba($primary-color, 0.24);
        border-radius: 0;
        background: transparent;
        padding: 10px;

        .module-header {
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 10px;
          min-height: 28px;

          .module-hint {
            font-size: 12px;
            color: $text-color-secondary;
          }
        }

        .module-body {
          margin-top: 8px;
          padding-top: 8px;
          border-top: 1px dashed rgba(148, 163, 184, 0.32);
        }
      }
    }

    .panel-tools {
      display: flex;
      justify-content: flex-end;
      margin-bottom: 8px;
    }

    .compact-item {
      margin-bottom: 0;
    }

    .config-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
      margin-bottom: 10px;
    }

    .switch-grid {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 10px;
    }

    .switch-grid.two-columns {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .advanced-collapse {
      margin-top: 6px;
      border: 1px solid rgba($primary-color, 0.24);
      border-radius: 0;
      background: transparent;

      :deep(.ant-collapse) {
        border-radius: 0 !important;
      }

      :deep(.ant-collapse-item),
      :deep(.ant-collapse-content) {
        border: 0 !important;
        border-radius: 0 !important;
        background: transparent !important;
      }

      :deep(.ant-collapse-header) {
        padding: 8px 0 !important;
        font-size: 13px;
        font-weight: 600;
      }

      :deep(.ant-collapse-content-box) {
        padding: 0 0 8px !important;
      }
    }

    :deep(.toggle-check) {
      margin: 0;
      line-height: 1;
    }

    :deep(.toggle-check .ant-checkbox-inner) {
      width: 18px;
      height: 18px;
      border-radius: 2px;
      border: 1px solid #cbd5e1;
      background: #fff;
      transition: border-color 0.2s ease, background-color 0.2s ease;
    }

    :deep(.toggle-check .ant-checkbox-inner::after) {
      border-width: 2px;
    }

    :deep(.toggle-check .ant-checkbox-checked .ant-checkbox-inner) {
      background: #2563eb;
      border-color: #2563eb;
    }

    :deep(.toggle-check .ant-checkbox + span) {
      display: none;
    }

    :deep(.toggle-check:hover .ant-checkbox-inner) {
      border-color: #2563eb;
    }
  }
}

:deep(.task-filter-dropdown) {
  left: 0 !important;
  top: 100% !important;
}

@media (max-width: 1200px) {
  .task-create-modal {
    .task-create-form {
      .create-form-layout {
        grid-template-columns: repeat(1, minmax(0, 1fr));
      }

      .config-grid,
      .switch-grid,
      .switch-grid.two-columns {
        grid-template-columns: repeat(1, minmax(0, 1fr));
      }

      .module-stack {
        .module-block {
          .module-header {
            align-items: flex-start;
            flex-direction: column;
          }
        }
      }
    }
  }
}

@media (max-width: 992px) {
  .task-layout {
    .task-table-card {
      .table-header-toolbar {
        .toolbar-right {
          width: 100%;

          .status-select,
          .keyword-input {
            width: 100%;
          }
        }
      }
    }
  }
}
</style>
