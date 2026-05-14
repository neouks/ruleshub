<template>
  <PageContainer>
    <div class="scan-layout">
      <aside class="scan-sidebar">
        <CyberCard class="scan-tools-card" :body-style="{ padding: 0 }">
          <div class="sidebar-header">
            <div>
              <div class="sidebar-title">扫描插件</div>
              <div class="sidebar-subtitle">启用状态与工作流能力</div>
            </div>
            <a-button size="small" @click="loadTools">
              <template #icon><reload-outlined /></template>
            </a-button>
            <a-button size="small" type="primary" ghost @click="handleOpenToolModal">
              <template #icon><plus-outlined /></template>
            </a-button>
          </div>

          <a-spin :spinning="toolsLoading">
            <div class="tool-list">
              <div
                v-for="tool in tools"
                :key="tool.name"
                class="tool-row"
                :class="[`tool-row--${tool.type}`, { 'is-disabled': tool.status !== 'enabled' }]"
              >
                <div class="tool-icon">
                  <radar-chart-outlined v-if="tool.type === 'poc'" />
                  <scan-outlined v-else-if="tool.type === 'fingerprint'" />
                  <folder-open-outlined v-else-if="tool.type === 'directory'" />
                  <tool-outlined v-else />
                </div>
                <div class="tool-meta">
                  <div class="tool-name">{{ tool.display_name || tool.name }}</div>
                  <div class="tool-desc">{{ tool.description || '-' }}</div>
                </div>
                <a-switch
                  size="small"
                  :checked="tool.status === 'enabled'"
                  :loading="toolStatusChanging === tool.name"
                  @change="(checked: boolean) => handleToggleTool(tool, checked)"
                />
              </div>
              <a-empty v-if="!tools.length && !toolsLoading" image="simple" description="暂无插件" />
            </div>
          </a-spin>
        </CyberCard>
      </aside>

      <main class="scan-main">
        <CyberCard class="scan-table-card" :body-style="{ padding: 0 }">
          <div class="table-header-toolbar">
            <div class="toolbar-top">
              <div class="toolbar-title">
                <div class="title-main">扫描任务</div>
                <div class="title-sub">插件编排、任务执行与结果汇总</div>
              </div>
              <div class="toolbar-right">
                <a-select
                  v-model:value="statusFilter"
                  class="status-select"
                  :options="statusFilterOptions"
                  :getPopupContainer="getToolbarPopupContainer"
                  popupClassName="task-filter-dropdown"
                  placement="bottomLeft"
                />
                <a-input
                  v-model:value="keyword"
                  allow-clear
                  placeholder="搜索任务 / 目标 / 插件"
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
            :data-source="tasks"
            :row-key="getRowKey"
            :loading="loading"
            :pagination="pagination"
            size="middle"
            class="cyber-table"
            @change="handleTableChange"
            @resizeColumn="handleResizeColumn"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'name'">
                <div class="task-name-cell">
                  <span class="task-name">{{ record.name }}</span>
                  <span class="task-id">{{ record.id }}</span>
                </div>
              </template>

              <template v-else-if="column.key === 'workflow'">
                <div class="workflow-cell">
                  <span
                    v-for="step in record.workflow.steps"
                    :key="`${record.id}-${step.id}`"
                    class="module-chip"
                    :class="[`module-chip--${step.tool_type}`, `is-${step.status}`]"
                  >
                    <radar-chart-outlined v-if="step.tool_type === 'poc'" />
                    <scan-outlined v-else-if="step.tool_type === 'fingerprint'" />
                    <folder-open-outlined v-else-if="step.tool_type === 'directory'" />
                    <tool-outlined v-else />
                    {{ step.name }}
                  </span>
                </div>
              </template>

              <template v-else-if="column.key === 'targets'">
                <div class="target-cell">
                  <code class="target-preview">{{ formatTargetPreview(record.targets) }}</code>
                  <span class="target-count">{{ record.targets.length }} 个目标</span>
                </div>
              </template>

              <template v-else-if="column.key === 'status'">
                <a-badge :status="getStatusBadge(record.status)" :text="getStatusText(record.status)" />
              </template>

              <template v-else-if="column.key === 'summary'">
                <div class="summary-cell">
                  <span>步骤 {{ record.summary.finished_steps }}/{{ record.summary.total_steps }}</span>
                  <span>指纹 {{ record.summary.fingerprints }}</span>
                  <span>目录 {{ record.summary.directories }}</span>
                  <span>POC {{ record.summary.poc_matches }}</span>
                </div>
              </template>

              <template v-else-if="column.key === 'created_at'">
                {{ formatDateTime(record.created_at) }}
              </template>

              <template v-else-if="column.key === 'action'">
                <a-space>
                  <a class="action-btn" @click="handleViewReport(record)">报告</a>
                  <a-divider type="vertical" />
                  <a class="action-btn" @click="refreshTask(record.id)">刷新</a>
                </a-space>
              </template>
            </template>
          </a-table>
        </CyberCard>
      </main>
    </div>

    <a-modal
      v-model:open="createModalVisible"
      title="新建扫描任务"
      :confirm-loading="creating"
      width="980px"
      ok-text="创建任务"
      cancel-text="取消"
      centered
      @ok="handleCreateTask"
    >
      <div class="task-create-modal">
        <a-form layout="vertical" class="task-create-form">
          <div class="create-form-layout">
            <div class="create-form-left">
              <a-form-item label="任务名称" required>
                <a-input v-model:value="createForm.taskName" allow-clear placeholder="例如：外网资产巡检" />
              </a-form-item>

              <a-form-item label="扫描目标" required>
                <a-textarea
                  v-model:value="createForm.targetsText"
                  :rows="14"
                  placeholder="支持批量输入，每行一个目标，例如 https://example.com"
                />
                <div class="field-tip">已识别 {{ createTargetCount }} 个目标</div>
              </a-form-item>
            </div>

            <div class="create-form-right">
              <a-form-item label="工作流编排" required>
                <div class="workflow-builder">
                  <div
                    v-for="(step, index) in workflowSteps"
                    :key="step.key"
                    class="workflow-step-card"
                    :class="{ 'is-disabled': !step.enabled }"
                  >
                    <div class="step-header">
                      <div class="step-title">
                        <span class="step-index">{{ index + 1 }}</span>
                        <a-select
                          v-model:value="step.toolName"
                          class="step-tool-select"
                          :options="enabledToolOptions"
                          :getPopupContainer="getModalPopupContainer"
                          popupClassName="task-filter-dropdown"
                          placement="bottomLeft"
                          @change="() => handleStepToolChange(step)"
                        />
                      </div>
                      <div class="step-actions">
                        <a-switch v-model:checked="step.enabled" size="small" />
                        <a-button size="small" type="text" danger @click="removeWorkflowStep(step.key)">
                          <template #icon><delete-outlined /></template>
                        </a-button>
                      </div>
                    </div>

                    <div class="step-body">
                      <a-form-item label="输入来源" class="compact-item">
                        <a-select
                          v-model:value="step.inputFrom"
                          mode="multiple"
                          allow-clear
                          placeholder="默认使用原始目标"
                          :options="buildInputFromOptions(index)"
                          :getPopupContainer="getModalPopupContainer"
                          popupClassName="task-filter-dropdown"
                          placement="bottomLeft"
                        />
                      </a-form-item>

                      <div class="config-grid">
                        <template v-if="getStepTool(step)?.type === 'fingerprint'">
                          <a-form-item label="规则关键字" class="compact-item">
                            <a-input v-model:value="step.options.keyword" allow-clear placeholder="按名称或标签筛选" />
                          </a-form-item>
                          <a-form-item label="规则数量" class="compact-item">
                            <a-input-number v-model:value="step.options.limit" :min="1" :max="200" style="width: 100%" />
                          </a-form-item>
                        </template>

                        <template v-else-if="getStepTool(step)?.type === 'directory'">
                          <a-form-item label="字典名称" class="compact-item">
                            <a-input v-model:value="step.options.dictionary_name" allow-clear placeholder="例如 general" />
                          </a-form-item>
                          <a-form-item label="最大字典数" class="compact-item">
                            <a-input-number v-model:value="step.options.max_words" :min="1" :max="500" style="width: 100%" />
                          </a-form-item>
                        </template>

                        <template v-else-if="getStepTool(step)?.type === 'poc'">
                          <a-form-item label="POC分类" class="compact-item">
                            <a-input v-model:value="step.options.category" allow-clear placeholder="按分类筛选" />
                          </a-form-item>
                          <a-form-item label="风险等级" class="compact-item">
                            <a-select
                              v-model:value="step.options.severities"
                              mode="multiple"
                              allow-clear
                              :options="severityOptions"
                              :getPopupContainer="getModalPopupContainer"
                              popupClassName="task-filter-dropdown"
                              placement="bottomLeft"
                            />
                          </a-form-item>
                          <a-form-item label="ID关键字" class="compact-item">
                            <a-input v-model:value="step.options.id_keyword" allow-clear />
                          </a-form-item>
                          <a-form-item label="名称关键字" class="compact-item">
                            <a-input v-model:value="step.options.name_keyword" allow-clear />
                          </a-form-item>
                        </template>

                        <template v-else>
                          <a-form-item label="超时时间" class="compact-item">
                            <a-input-number v-model:value="step.options.timeout_seconds" :min="1" :max="3600" style="width: 100%" />
                          </a-form-item>
                        </template>
                      </div>
                    </div>
                  </div>
                </div>

                <a-button class="add-step-btn" block @click="addWorkflowStep">
                  <template #icon><plus-outlined /></template>
                  添加插件步骤
                </a-button>
              </a-form-item>
            </div>
          </div>
        </a-form>
      </div>
    </a-modal>

    <a-modal
      v-model:open="toolModalVisible"
      title="新增扫描插件"
      :confirm-loading="savingTool"
      width="620px"
      ok-text="保存插件"
      cancel-text="取消"
      centered
      @ok="handleSaveTool"
    >
      <a-form layout="vertical" class="tool-create-form">
        <div class="config-grid">
          <a-form-item label="插件名称" required>
            <a-input v-model:value="toolForm.name" allow-clear placeholder="例如 httpx_custom" />
          </a-form-item>
          <a-form-item label="展示名称" required>
            <a-input v-model:value="toolForm.displayName" allow-clear placeholder="例如 HTTPX 探测" />
          </a-form-item>
        </div>
        <a-form-item label="命令路径" required>
          <a-input v-model:value="toolForm.command" allow-clear placeholder="例如 /usr/local/bin/httpx" />
        </a-form-item>
        <a-form-item label="命令参数">
          <a-input v-model:value="toolForm.argsText" allow-clear placeholder="例如 -u {{target}} -json" />
        </a-form-item>
        <a-form-item label="说明">
          <a-textarea v-model:value="toolForm.description" :rows="3" allow-clear />
        </a-form-item>
      </a-form>
    </a-modal>
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { message, Modal, type TablePaginationConfig } from 'ant-design-vue';
import {
  DeleteOutlined,
  FolderOpenOutlined,
  PlusOutlined,
  RadarChartOutlined,
  ReloadOutlined,
  ScanOutlined,
  SearchOutlined,
  ToolOutlined,
} from '@ant-design/icons-vue';
import PageContainer from '@/components/PageContainer.vue';
import CyberCard from '@/components/CyberCard.vue';
import { createScanTask, getScanTaskDetail, listScanTasks, listScanTools, saveScanTool, updateScanToolStatus } from '@/api/task';
import { formatDateTimeLocale as formatDateTime } from '@/utils/date';
import { useResizableTableColumns } from '@/utils/tableResizable';
import { splitNonEmptyLines } from '@/utils/text';
import type { ScanTask, ScanTaskStatus, ScanTool } from '@/types/api';

type TaskStatusFilter = 'all' | ScanTaskStatus;

interface WorkflowStepForm {
  key: string;
  toolName: string;
  enabled: boolean;
  inputFrom: string[];
  options: Record<string, unknown>;
}

const loading = ref(false);
const toolsLoading = ref(false);
const creating = ref(false);
const savingTool = ref(false);
const createModalVisible = ref(false);
const toolModalVisible = ref(false);
const toolStatusChanging = ref('');
const statusFilter = ref<TaskStatusFilter>('all');
const keyword = ref('');
const tasks = ref<ScanTask[]>([]);
const tools = ref<ScanTool[]>([]);
const workflowSteps = ref<WorkflowStepForm[]>([]);
const pollingTimer = ref<number | null>(null);
const pagination = reactive<TablePaginationConfig>({
  current: 1,
  pageSize: 10,
  total: 0,
  showSizeChanger: true,
  showTotal: (total) => `共 ${total} 条`,
});

const createForm = reactive({
  taskName: '',
  targetsText: '',
});

const toolForm = reactive({
  name: '',
  displayName: '',
  command: '',
  argsText: '',
  description: '',
});

const columns = computed(() => [
  { title: '任务名称', key: 'name', width: 190 },
  { title: '工作流', key: 'workflow', width: 280 },
  { title: '扫描目标', key: 'targets' },
  { title: '状态', key: 'status', width: 110 },
  { title: '结果摘要', key: 'summary', width: 220 },
  { title: '创建时间', key: 'created_at', width: 168 },
  { title: '操作', key: 'action', width: 110, align: 'right' },
]);
const { tableColumns, handleResizeColumn } = useResizableTableColumns(columns);

const statusFilterOptions = [
  { label: '全部状态', value: 'all' },
  { label: '排队中', value: 'pending' },
  { label: '运行中', value: 'running' },
  { label: '已完成', value: 'completed' },
  { label: '失败', value: 'failed' },
  { label: '已停止', value: 'stopped' },
];

const severityOptions = [
  { label: 'Critical', value: 'critical' },
  { label: 'High', value: 'high' },
  { label: 'Medium', value: 'medium' },
  { label: 'Low', value: 'low' },
  { label: 'Info', value: 'info' },
];

const enabledTools = computed(() => tools.value.filter((tool) => tool.status === 'enabled'));

const enabledToolOptions = computed(() => enabledTools.value.map((tool) => ({
  label: tool.display_name || tool.name,
  value: tool.name,
})));

const taskStats = computed(() => ({
  total: pagination.total || tasks.value.length,
  running: tasks.value.filter((item) => item.status === 'running').length,
  completed: tasks.value.filter((item) => item.status === 'completed').length,
  failed: tasks.value.filter((item) => item.status === 'failed').length,
}));

const createTargetCount = computed(() => splitNonEmptyLines(createForm.targetsText).length);

const STATUS_BADGE_MAP: Record<ScanTaskStatus, 'success' | 'processing' | 'error' | 'default' | 'warning'> = {
  completed: 'success',
  running: 'processing',
  failed: 'error',
  pending: 'default',
  stopped: 'warning',
};

const STATUS_TEXT_MAP: Record<ScanTaskStatus, string> = {
  completed: '已完成',
  running: '运行中',
  failed: '失败',
  pending: '排队中',
  stopped: '已停止',
};

const getRowKey = (record: ScanTask) => record.id;
const getStatusBadge = (status: ScanTaskStatus) => STATUS_BADGE_MAP[status] || 'default';
const getStatusText = (status: ScanTaskStatus) => STATUS_TEXT_MAP[status] || status;

const getToolbarPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.table-header-toolbar') as HTMLElement
    || triggerNode.parentElement as HTMLElement
    || document.body;
};

const getModalPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.task-create-modal') as HTMLElement
    || triggerNode.closest('.ant-modal-content') as HTMLElement
    || triggerNode.parentElement as HTMLElement
    || document.body;
};

const formatTargetPreview = (targets: string[]) => {
  if (!targets.length) return '-';
  if (targets.length === 1) return targets[0];
  return `${targets[0]} +${targets.length - 1}`;
};

const getStepTool = (step: WorkflowStepForm) => {
  return tools.value.find((tool) => tool.name === step.toolName);
};

const createDefaultOptions = (tool?: ScanTool): Record<string, unknown> => {
  if (!tool) return {};
  if (tool.type === 'fingerprint') return { keyword: '', limit: 20 };
  if (tool.type === 'directory') return { dictionary_name: '', max_words: 50 };
  if (tool.type === 'poc') return { category: '', id_keyword: '', name_keyword: '', severities: ['critical', 'high'], limit: 20 };
  return { timeout_seconds: 120 };
};

const resetCreateForm = () => {
  createForm.taskName = '';
  createForm.targetsText = '';
  workflowSteps.value = [];
  addWorkflowStep();
};

const resetToolForm = () => {
  toolForm.name = '';
  toolForm.displayName = '';
  toolForm.command = '';
  toolForm.argsText = '';
  toolForm.description = '';
};

const addWorkflowStep = () => {
  const defaultTool = enabledTools.value[0];
  const key = `step-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`;
  workflowSteps.value.push({
    key,
    toolName: defaultTool?.name || '',
    enabled: true,
    inputFrom: [],
    options: createDefaultOptions(defaultTool),
  });
};

const removeWorkflowStep = (key: string) => {
  if (workflowSteps.value.length <= 1) {
    message.warning('至少保留一个工作流步骤');
    return;
  }
  workflowSteps.value = workflowSteps.value.filter((step) => step.key !== key);
};

const handleStepToolChange = (step: WorkflowStepForm) => {
  step.inputFrom = [];
  step.options = createDefaultOptions(getStepTool(step));
};

const buildInputFromOptions = (index: number) => {
  return workflowSteps.value.slice(0, index).map((step, stepIndex) => ({
    label: `${stepIndex + 1}. ${getStepTool(step)?.display_name || step.toolName || step.key}`,
    value: step.key,
  }));
};

const loadTools = async () => {
  toolsLoading.value = true;
  try {
    const res = await listScanTools();
    tools.value = res.items || [];
    if (!workflowSteps.value.length && enabledTools.value.length) {
      addWorkflowStep();
    }
  } finally {
    toolsLoading.value = false;
  }
};

const loadTasks = async () => {
  loading.value = true;
  try {
    const res = await listScanTasks({
      page: Number(pagination.current || 1),
      page_size: Number(pagination.pageSize || 10),
      status: statusFilter.value === 'all' ? '' : statusFilter.value,
      keyword: keyword.value.trim() || undefined,
    });
    tasks.value = res.items || [];
    pagination.total = res.total;
    pagination.current = res.page;
    pagination.pageSize = res.page_size;
  } finally {
    loading.value = false;
  }
};

const handleSearch = () => {
  pagination.current = 1;
  loadTasks();
};

const handleReset = () => {
  statusFilter.value = 'all';
  keyword.value = '';
  pagination.current = 1;
  loadTasks();
};

const handleTableChange = (nextPagination: TablePaginationConfig) => {
  pagination.current = nextPagination.current || 1;
  pagination.pageSize = nextPagination.pageSize || 10;
  loadTasks();
};

const handleOpenCreateModal = () => {
  resetCreateForm();
  createModalVisible.value = true;
};

const handleOpenToolModal = () => {
  resetToolForm();
  toolModalVisible.value = true;
};

const handleToggleTool = async (tool: ScanTool, checked: boolean) => {
  toolStatusChanging.value = tool.name;
  try {
    const next = await updateScanToolStatus(tool.name, checked ? 'enabled' : 'disabled');
    tools.value = tools.value.map((item) => (item.name === next.name ? next : item));
    message.success(checked ? '插件已启用' : '插件已禁用');
  } finally {
    toolStatusChanging.value = '';
  }
};

const handleSaveTool = async () => {
  if (!toolForm.name.trim()) {
    message.warning('请输入插件名称');
    return;
  }
  if (!toolForm.displayName.trim()) {
    message.warning('请输入展示名称');
    return;
  }
  if (!toolForm.command.trim()) {
    message.warning('请输入命令路径');
    return;
  }

  savingTool.value = true;
  try {
    const saved = await saveScanTool({
      name: toolForm.name.trim(),
      display_name: toolForm.displayName.trim(),
      type: 'command',
      status: 'enabled',
      command: toolForm.command.trim(),
      args: splitNonEmptyArgs(toolForm.argsText),
      description: toolForm.description.trim(),
    });
    tools.value = [saved, ...tools.value.filter((tool) => tool.name !== saved.name)];
    toolModalVisible.value = false;
    resetToolForm();
    message.success('扫描插件已保存');
  } finally {
    savingTool.value = false;
  }
};

const validateCreateForm = () => {
  if (!createForm.taskName.trim()) {
    message.warning('请输入任务名称');
    return false;
  }
  if (!createTargetCount.value) {
    message.warning('请至少输入一个扫描目标');
    return false;
  }
  if (!workflowSteps.value.some((step) => step.enabled && step.toolName)) {
    message.warning('请至少启用一个插件步骤');
    return false;
  }
  return true;
};

const handleCreateTask = async () => {
  if (!validateCreateForm()) return;
  creating.value = true;
  try {
    const stepKeyToID = new Map<string, string>();
    workflowSteps.value.forEach((step, index) => {
      stepKeyToID.set(step.key, `step-${index + 1}`);
    });

    const payload = {
      name: createForm.taskName.trim(),
      targets: splitNonEmptyLines(createForm.targetsText),
      workflow: {
        mode: 'pipeline',
        steps: workflowSteps.value.map((step, index) => ({
          id: stepKeyToID.get(step.key) || `step-${index + 1}`,
          tool_name: step.toolName,
          enabled: step.enabled,
          input_from: step.inputFrom.map((key) => stepKeyToID.get(key)).filter(Boolean) as string[],
          options: step.options,
        })),
      },
    };
    await createScanTask(payload);
    message.success('扫描任务已创建');
    createModalVisible.value = false;
    resetCreateForm();
    await loadTasks();
    startPolling();
  } finally {
    creating.value = false;
  }
};

const refreshTask = async (id: string) => {
  const task = await getScanTaskDetail(id);
  tasks.value = tasks.value.map((item) => (item.id === id ? task : item));
};

const handleViewReport = (record: ScanTask) => {
  const stepLines = record.workflow.steps.map((step) => {
    const count = step.output?.length || 0;
    const error = step.error ? `，错误：${step.error}` : '';
    return `${step.name}：${getStepStatusText(step.status)}，发现 ${count} 条${error}`;
  });
  Modal.info({
    title: `扫描报告 - ${record.name}`,
    width: 760,
    okText: '关闭',
    content: hReportContent(record, stepLines),
  });
};

const hReportContent = (record: ScanTask, stepLines: string[]) => {
  return [
    `目标数量：${record.summary.targets}`,
    `指纹命中：${record.summary.fingerprints}`,
    `目录发现：${record.summary.directories}`,
    `POC命中：${record.summary.poc_matches}`,
    ...stepLines,
  ].join('\n');
};

const getStepStatusText = (status: string) => {
  if (status === 'completed') return '完成';
  if (status === 'running') return '运行中';
  if (status === 'failed') return '失败';
  if (status === 'skipped') return '跳过';
  return '排队中';
};

const splitNonEmptyArgs = (raw: string) => {
  return raw.split(/\s+/).map((item) => item.trim()).filter(Boolean);
};

const startPolling = () => {
  stopPolling();
  pollingTimer.value = window.setInterval(async () => {
    if (!tasks.value.some((task) => task.status === 'running' || task.status === 'pending')) {
      stopPolling();
      return;
    }
    await loadTasks();
  }, 4000);
};

const stopPolling = () => {
  if (pollingTimer.value !== null) {
    window.clearInterval(pollingTimer.value);
    pollingTimer.value = null;
  }
};

onMounted(async () => {
  await Promise.all([loadTools(), loadTasks()]);
  if (tasks.value.some((task) => task.status === 'running' || task.status === 'pending')) {
    startPolling();
  }
});

onBeforeUnmount(() => {
  stopPolling();
});
</script>

<style lang="scss" scoped>
.scan-layout {
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  gap: 14px;
  align-items: start;

  .scan-sidebar,
  .scan-main {
    min-width: 0;
  }

  .scan-tools-card,
  .scan-table-card {
    height: 100%;
  }
}

.sidebar-header {
  padding: 14px;
  border-bottom: 1px solid #e5edf8;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  background: linear-gradient(180deg, #ffffff 0%, #fbfdff 100%);

  .sidebar-title {
    font-size: 15px;
    font-weight: 700;
    color: $text-color;
  }

  .sidebar-subtitle {
    margin-top: 2px;
    font-size: 12px;
    color: $text-color-secondary;
  }
}

.tool-list {
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;

  .tool-row {
    min-height: 72px;
    padding: 10px;
    border: 1px solid rgba($primary-color, 0.18);
    border-radius: 6px;
    display: grid;
    grid-template-columns: 30px minmax(0, 1fr) auto;
    align-items: center;
    gap: 10px;
    background: #fff;

    &.is-disabled {
      opacity: 0.62;
      background: #f8fafc;
    }
  }

  .tool-icon {
    width: 30px;
    height: 30px;
    border-radius: 6px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: rgba($primary-color, 0.08);
    color: $primary-color;
  }

  .tool-meta {
    min-width: 0;
  }

  .tool-name {
    font-size: 13px;
    font-weight: 700;
    color: $text-color;
  }

  .tool-desc {
    margin-top: 3px;
    font-size: 12px;
    line-height: 1.35;
    color: $text-color-secondary;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
  }
}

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
    min-width: 240px;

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
      width: 128px;
    }

    .keyword-input {
      width: 260px;
    }
  }

  :deep(.ant-btn-default),
  :deep(.ant-input),
  :deep(.ant-select-selector) {
    background: transparent;
    border-color: rgba($primary-color, 0.38);
    box-shadow: none;
  }

  .stats-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;

    .stats-item {
      min-width: 96px;
      padding: 6px 10px;
      border: 1px solid rgba($primary-color, 0.3);
      border-radius: 6px;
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
        font-weight: 700;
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
    padding: 7px 8px !important;
  }

  .task-name-cell {
    display: flex;
    flex-direction: column;
    gap: 2px;

    .task-name {
      font-size: 13px;
      font-weight: 700;
      color: $text-color;
    }

    .task-id {
      font-size: 11px;
      color: #94a3b8;
      word-break: break-all;
    }
  }

  .workflow-cell {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .module-chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 7px;
    border: 1px solid rgba(148, 163, 184, 0.34);
    border-radius: 5px;
    font-size: 12px;
    color: #475569;
    background: #fff;

    &.module-chip--fingerprint {
      border-color: rgba(37, 99, 235, 0.32);
      color: #1d4ed8;
    }

    &.module-chip--directory {
      border-color: rgba(13, 148, 136, 0.34);
      color: #0f766e;
    }

    &.module-chip--poc {
      border-color: rgba(225, 29, 72, 0.34);
      color: #be123c;
    }

    &.is-running {
      background: rgba(24, 144, 255, 0.08);
    }

    &.is-failed {
      background: rgba(245, 34, 45, 0.08);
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

  .summary-cell {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
    font-size: 12px;
    color: $text-color-secondary;
  }

  .action-btn {
    font-size: 13px;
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
      grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
      gap: 14px;
      align-items: start;
    }

    .create-form-left,
    .create-form-right {
      min-width: 0;
    }
  }
}

.workflow-builder {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.workflow-step-card {
  padding: 10px;
  border: 1px solid rgba($primary-color, 0.24);
  border-radius: 6px;
  background: #fff;

  &.is-disabled {
    background: #f8fafc;
    opacity: 0.72;
  }

  .step-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }

  .step-title {
    min-width: 0;
    flex: 1;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .step-index {
    width: 24px;
    height: 24px;
    border-radius: 6px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    font-weight: 700;
    color: $primary-color;
    background: rgba($primary-color, 0.08);
  }

  .step-tool-select {
    min-width: 0;
    flex: 1;
  }

  .step-actions {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .step-body {
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px dashed rgba(148, 163, 184, 0.32);
  }
}

.compact-item {
  margin-bottom: 0;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.add-step-btn {
  margin-top: 8px;
  color: $primary-color;
  border-color: rgba($primary-color, 0.42);
  background: transparent;
}

:deep(.task-filter-dropdown) {
  border-radius: 6px;
}

@media (max-width: 1180px) {
  .scan-layout {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 992px) {
  .task-create-modal {
    .task-create-form {
      .create-form-layout,
      .config-grid {
        grid-template-columns: 1fr;
      }
    }
  }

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
</style>
