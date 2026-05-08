<template>
  <PageContainer>
    <div class="poc-layout">
      <aside class="filter-sidebar">
        <CyberCard title="资产过滤" class="sidebar-card">
          <div class="sidebar-section">
            <div class="section-subtitle">危害</div>
            <div class="tag-rank">
              <div v-for="item in severityStatsView" :key="item.value" class="tag-rank-item">
                <a-checkbox
                  class="tag-checkbox"
                  :checked="selectedSeverity.includes(item.value)"
                  @change="handleSeverityToggle(item.value)"
                >
                  <span class="severity-label">{{ item.label }}</span>
                </a-checkbox>
                <span class="tag-count">{{ item.count }}</span>
              </div>
            </div>
          </div>

          <a-divider />

          <div class="sidebar-section">
            <div class="section-subtitle">Top Tags</div>
            <div class="tag-rank">
              <div v-for="item in tagStatsView" :key="item.tag" class="tag-rank-item">
                <a-checkbox
                  class="tag-checkbox"
                  :checked="selectedTags.includes(item.tag)"
                  @change="handleTagToggle(item.tag)"
                >
                  <a-tag class="sidebar-tag" :style="getStableTagStyle(item.tag)">{{ item.tag }}</a-tag>
                </a-checkbox>
                <span class="tag-count">{{ item.count }}</span>
              </div>
            </div>
          </div>

          <a-divider />

          <div class="sidebar-section">
            <div class="section-subtitle">分类</div>
            <div class="category-tree-panel">
              <div class="category-tree-toolbar">
                <span class="category-tree-title">分类导航</span>
                <a-tooltip title="收起全部">
                  <a-button type="text" size="small" class="category-tree-icon-btn" @click="collapseAllCategoryTree">
                    <template #icon><shrink-outlined /></template>
                  </a-button>
                </a-tooltip>
              </div>
              <a-tree
                class="category-filter-tree"
                block-node
                :switcher-icon="renderCategoryTreeSwitcherIcon"
                :tree-data="categoryFilterTreeData"
                :selected-keys="categoryTreeSelectedKeys"
                :expanded-keys="categoryTreeExpandedKeys"
                :auto-expand-parent="categoryTreeAutoExpandParent"
                @select="handleCategoryTreeSelect"
                @expand="handleCategoryTreeExpand"
              />
            </div>
          </div>

          <a-divider />

          <div class="sidebar-section">
            <div class="section-subtitle">Top Tags 分布</div>
            <div class="mini-chart-wrapper" :class="{ 'is-empty': isTagsChartEmpty }">
              <div v-if="isTagsChartEmpty" class="mini-chart-empty">暂无分布数据</div>
              <div v-else class="tag-donut-mini">
                <div class="tag-donut-visual" aria-label="Top Tags 分布图">
                  <svg class="tag-donut-svg" viewBox="0 0 160 160" role="img">
                    <circle class="tag-donut-track" cx="80" cy="80" :r="TAG_DONUT_RADIUS" fill="none" />
                    <circle
                      v-for="segment in tagDonutSegments"
                      :key="segment.tag"
                      class="tag-donut-segment"
                      cx="80"
                      cy="80"
                      :r="TAG_DONUT_RADIUS"
                      :stroke="segment.color"
                      :stroke-dasharray="segment.dashArray"
                      :stroke-dashoffset="segment.dashOffset"
                      fill="none"
                      transform="rotate(-90 80 80)"
                    >
                      <title>{{ segment.tag }} {{ segment.count }} 条 {{ segment.percentage }}</title>
                    </circle>
                    <text class="tag-donut-center-value" x="80" y="76" text-anchor="middle">{{ tagDonutTotalText }}</text>
                    <text class="tag-donut-center-label" x="80" y="95" text-anchor="middle">Tags</text>
                  </svg>
                </div>
                <div class="tag-donut-legend">
                  <div v-for="item in tagDonutSegments" :key="item.tag" class="tag-donut-legend-item">
                    <span class="tag-donut-dot" :style="{ backgroundColor: item.color }" />
                    <span class="tag-donut-name" :title="item.tag">{{ item.tag }}</span>
                    <span class="tag-donut-percent">{{ item.percentage }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </CyberCard>
      </aside>

      <div class="main-content-panel">
        <CyberCard class="table-container-card">
          <div class="table-header-toolbar">
            <div class="toolbar-top">
              <div class="toolbar-title">
                <div class="title-main">POC检索</div>
                <div class="title-sub">统一筛选入口，支持关键词、标签、来源、风险等级与时间范围查询</div>
              </div>
              <div class="toolbar-right">
                <a-button type="text" class="collapse-toggle" @click="toggleSearchPanel">
                  <template #icon>
                    <up-outlined v-if="searchExpanded" />
                    <down-outlined v-else />
                  </template>
                  {{ searchExpanded ? '收起筛选' : '展开筛选' }}
                </a-button>
                <a-tooltip title="重置筛选条件">
                  <a-button
                    class="toolbar-icon-btn"
                    :class="{ 'toolbar-icon-btn--animating': refreshBtnAnimating }"
                    @click="handleToolbarRefresh"
                  >
                    <template #icon><reload-outlined /></template>
                  </a-button>
                </a-tooltip>
                <a-button :loading="exportLoading" @click="handleExport">
                  <template #icon><download-outlined /></template>
                  导出
                </a-button>
                <a-upload
                  :show-upload-list="false"
                  accept=".zip,application/zip"
                  :custom-request="handleImportPocs"
                >
                  <a-button :loading="importLoading">
                    <template #icon><upload-outlined /></template>
                    导入
                  </a-button>
                </a-upload>
                <a-popconfirm
                  v-if="selectedRowKeys.length > 0"
                  title="确认删除选中的 POC？"
                  ok-text="确认"
                  cancel-text="取消"
                  @confirm="handleBatchDelete"
                >
                  <a-button danger size="middle" :loading="batchDeleting">
                    <template #icon><delete-outlined /></template>
                    删除
                  </a-button>
                </a-popconfirm>
                <a-button type="primary" ghost @click="openCreateModal">
                  <template #icon><plus-outlined /></template>
                  提交 POC
                </a-button>
              </div>
            </div>

            <transition name="search-panel">
              <div v-show="searchExpanded" class="search-panel">
                <a-form layout="vertical" class="search-form">
                  <div class="search-grid">
                    <a-form-item label="关键词" class="search-item keyword">
                      <a-input
                        v-model:value="keyword"
                        placeholder="输入POC名称"
                        allow-clear
                        @pressEnter="handleSearch"
                      />
                    </a-form-item>
                    <a-form-item label="内容片段" class="search-item content">
                      <a-input
                        v-model:value="content"
                        placeholder="输入 YAML 关键内容"
                        allow-clear
                        @pressEnter="handleSearch"
                      />
                    </a-form-item>
                    <a-form-item label="Tags" class="search-item tags">
                      <a-select
                        v-model:value="selectedTags"
                        mode="tags"
                        allow-clear
                        placeholder="选择或输入 Tags"
                        :token-separators="[',']"
                        :getPopupContainer="getToolbarPopupContainer"
                        popupClassName="search-filter-dropdown"
                        :dropdownAlign="selectDropdownAlign"
                        placement="bottomLeft"
                      >
                        <a-select-option v-for="tag in topTags" :key="tag" :value="tag">
                          {{ tag }}
                        </a-select-option>
                      </a-select>
                    </a-form-item>
                    <a-form-item label="来源" class="search-item source">
                      <a-select
                        v-model:value="sourceFilter"
                        allow-clear
                        placeholder="选择来源"
                        :getPopupContainer="getToolbarPopupContainer"
                        popupClassName="search-filter-dropdown"
                        :dropdownAlign="selectDropdownAlign"
                        placement="bottomLeft"
                      >
                        <a-select-option v-for="source in sourceOptions" :key="source" :value="source">
                          {{ source }}
                        </a-select-option>
                      </a-select>
                    </a-form-item>
                    <a-form-item label="风险等级" class="search-item severity">
                      <a-select
                        v-model:value="selectedSeveritySingle"
                        allow-clear
                        placeholder="选择风险等级"
                        :getPopupContainer="getToolbarPopupContainer"
                        popupClassName="search-filter-dropdown"
                        :dropdownAlign="selectDropdownAlign"
                        placement="bottomLeft"
                      >
                        <a-select-option v-for="sev in severities" :key="sev.value" :value="sev.value">
                          {{ sev.label }}
                        </a-select-option>
                      </a-select>
                    </a-form-item>
                    <a-form-item label="时间范围" class="search-item time">
                      <a-range-picker
                        v-model:value="dateRange"
                        class="date-range-inline"
                        :getPopupContainer="getToolbarPopupContainer"
                        placement="bottomLeft"
                      />
                    </a-form-item>
                  </div>
                  <div class="search-footer">
                    <a-space>
                      <a-button type="primary" @click="handleSearch">搜索</a-button>
                      <a-button @click="handleReset">重置</a-button>
                    </a-space>
                  </div>
                </a-form>
              </div>
            </transition>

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
                @change="handleTableChange"
                @resizeColumn="handleResizeColumn"
                size="middle"
                class="cyber-table-scroll"
              >
                <template #bodyCell="{ column, record }">
                  <template v-if="column.key === 'name'">
                    <div class="poc-identity">
                      <div class="primary-name" @click="handleDetail(record)">{{ record.info.name }}</div>
                    </div>
                  </template>
                  <template v-else-if="column.key === 'author'">
                    <span class="author-cell">{{ record.info?.author || '-' }}</span>
                  </template>
                  <template v-else-if="column.key === 'severity'">
                    <div class="severity-badge" :class="record.info.severity">
                      {{ getSeverityText(record.info.severity) }}
                    </div>
                  </template>
                  <template v-else-if="column.key === 'tags'">
                    <div class="tags-cell">
                      <a-tag
                        v-for="(tag, index) in getVisibleTags(record.info?.tags)"
                        :key="`${tag}-${index}`"
                        :style="getStableTagStyle(tag)"
                        class="table-filter-tag"
                        @click="handleTableTagFilter(tag)"
                      >
                        {{ tag }}
                      </a-tag>
                      <a-tooltip v-if="getHiddenTagCount(record.info?.tags)" :title="getTagTooltip(record.info?.tags)">
                        <a-tag>
                          +{{ getHiddenTagCount(record.info?.tags) }}
                        </a-tag>
                      </a-tooltip>
                      <span v-if="!record.info?.tags?.length" class="tags-empty">-</span>
                    </div>
                  </template>
                </template>
              </a-table>
            </div>
          </transition>
        </CyberCard>
      </div>
    </div>

    <a-modal
      v-model:open="detailModalVisible"
      title="POC 详情"
      width="1480px"
      :footer="null"
      :body-style="{ padding: '32px 36px 36px' }"
      @cancel="handleCloseDetailModal"
      centered
    >
      <div class="poc-detail-modal">
        <a-spin v-if="detailLoading" size="large" />
        <template v-else-if="detailData">
          <div class="detail-header">
            <div class="detail-title-row">
              <div class="detail-title">{{ detailEditing ? detailEditFields.name || '未命名POC' : detailData.info?.name }}</div>
              <a-space class="detail-action-group" size="middle">
                <template v-if="!detailEditing">
                  <a-button class="detail-action-btn" size="middle" @click="openDetailEdit">编辑</a-button>
                  <a-button class="detail-action-btn" size="middle" :loading="detailShareCreating" @click="handleCreateDetailShare">分享</a-button>
                  <a-popconfirm
                    title="确认删除该 POC？"
                    ok-text="确认"
                    cancel-text="取消"
                    @confirm="handleDeleteDetailPoc"
                  >
                    <a-button class="detail-action-btn" danger size="middle" :loading="detailDeleting">删除</a-button>
                  </a-popconfirm>
                  <a-button class="detail-action-btn" size="middle" @click="handleOpenInNewTab">在新页打开</a-button>
                </template>
                <template v-else>
                  <a-button class="detail-action-btn" size="middle" @click="cancelDetailEdit">取消</a-button>
                  <a-button class="detail-action-btn" type="primary" size="middle" :loading="detailEditSaving" @click="handleDetailEditSave">保存修改</a-button>
                </template>
              </a-space>
            </div>
            <div class="detail-tags">
              <a-tag :color="getSeverityTagColor(detailCurrentSeverity)">
                {{ getSeverityText(detailCurrentSeverity || '') }}
              </a-tag>
              <a-tag
                v-for="(tag, index) in detailData.info?.tags || []"
                :key="`${tag}-${index}`"
                :style="getStableTagStyle(tag)"
              >
                {{ tag }}
              </a-tag>
            </div>
          </div>
          <div class="detail-grid">
            <div class="detail-left">
              <a-descriptions bordered :column="1" size="small" class="inline-edit-descriptions">
                <a-descriptions-item label="模板 ID">
                  <span>{{ detailEditing ? detailEditFields.templateId || '-' : detailData.template_id }}</span>
                </a-descriptions-item>
                <a-descriptions-item label="POC名称">
                  <span>{{ detailEditing ? detailEditFields.name || '未命名POC' : detailData.info?.name }}</span>
                </a-descriptions-item>
                <a-descriptions-item label="作者">
                  <span>{{ detailEditing ? detailEditFields.author || '-' : detailData.info?.author || '-' }}</span>
                </a-descriptions-item>
                <a-descriptions-item label="风险等级">
                  <span>{{ getSeverityText(detailCurrentSeverity || 'unknown') }}</span>
                </a-descriptions-item>
                <a-descriptions-item label="创建时间">{{ formatDateTime(detailData.created_at) }}</a-descriptions-item>
                <a-descriptions-item label="更新时间">{{ formatDateTime(detailData.updated_at) }}</a-descriptions-item>
              </a-descriptions>
              <div class="detail-desc">
                <div class="detail-section-title">POC描述</div>
                <p>{{ detailCurrentDescription || '暂无描述' }}</p>
                <div class="detail-references">
                  <div class="detail-section-title">参考链接</div>
                  <ul v-if="detailCurrentReferences.length">
                    <li v-for="ref in detailCurrentReferences" :key="ref">
                      <a :href="ref" target="_blank">{{ ref }}</a>
                    </li>
                  </ul>
                  <p v-else class="detail-empty-reference">{{ detailEditing ? '-' : '暂无参考链接' }}</p>
                </div>
              </div>
            </div>
            <div class="detail-right">
              <CodeViewer
                v-if="detailEditing"
                v-model="detailEditSource"
                :readonly="false"
                class="detail-code-editor detail-code-editor--editing"
              />
              <CodeViewer v-else :content="detailData.raw_content" class="detail-code-editor" />
            </div>
          </div>
        </template>
        <div v-else class="detail-empty">未找到该POC信息</div>
      </div>
    </a-modal>

    <a-modal
      v-model:open="createModalVisible"
      title="POC 生成器（支持多步骤）"
      width="1240px"
      centered
      :confirm-loading="creatingPoc"
      ok-text="保存 POC"
      cancel-text="取消"
      @ok="handleCreatePoc"
    >
      <div class="poc-generator-modal">
        <div class="generator-pane generator-pane--left">
          <div class="generator-section-title">基本信息</div>
          <a-form layout="vertical" class="generator-form">
            <a-form-item label="分类">
              <a-cascader
                v-model:value="createPocCategoryPath"
                v-model:open="createCategoryCascaderOpen"
                class="generator-category-cascader"
                :options="categoryCreateCascaderOptions"
                allow-clear
                show-search
                :loading="categoryLoading || creatingCategory"
                :change-on-select="true"
                :getPopupContainer="getCascaderPopupContainer"
                popupClassName="create-category-cascader-popup"
                placeholder="选择已有分类或点击末尾“+ 新增分类”"
                @change="handleCreateCategoryChange"
                @dropdownVisibleChange="handleCreateCategoryDropdownVisibleChange"
              />
            </a-form-item>

            <a-form-item label="漏洞名称" required>
              <a-input
                v-model:value="createPocForm.name"
                placeholder="例如：某系统 SQL 注入漏洞"
              />
            </a-form-item>

            <div class="generator-inline-grid">
              <a-form-item label="严重程度">
                <a-select
                  v-model:value="createPocForm.severity"
                  :getPopupContainer="getGeneratorPopupContainer"
                  popupClassName="generator-select-dropdown"
                  :dropdownAlign="selectDropdownAlign"
                  placement="bottomLeft"
                >
                  <a-select-option
                    v-for="severity in CREATE_POC_SEVERITY_OPTIONS"
                    :key="severity"
                    :value="severity"
                  >
                    {{ severity }}
                  </a-select-option>
                </a-select>
              </a-form-item>
              <a-form-item label="作者">
                <a-input v-model:value="createPocForm.author" placeholder="RULESHUB" />
              </a-form-item>
            </div>

            <a-form-item label="FOFA语句">
              <a-input
                v-model:value="createPocForm.fofaQuery"
                placeholder='例如：body="xxx" || title="xxx"'
              />
            </a-form-item>

            <a-form-item label="漏洞描述">
              <a-textarea
                v-model:value="createPocForm.description"
                :rows="2"
                placeholder="漏洞描述（可选）"
              />
            </a-form-item>

            <div class="generator-inline-grid">
              <a-form-item label="Tags（逗号分隔）">
                <a-input v-model:value="createPocForm.tagsText" placeholder="cve,rce,sql-injection" />
              </a-form-item>
              <a-form-item label="用户输入变量（可选）">
                <a-input
                  v-model:value="createPocForm.inputVariables"
                  placeholder="username,password,targetPath"
                />
              </a-form-item>
            </div>
          </a-form>

          <div class="generator-section-title generator-section-title--steps">请求步骤</div>
          <div class="generator-step-tip">
            可在原始 HTTP 请求包中直接使用 <code v-pre>{{变量名}}</code> 占位；变量来自“用户输入变量”。
          </div>
          <div class="generator-step-actions">
            <a-button type="primary" ghost size="small" @click="addCreatePocStep">添加请求</a-button>
          </div>
          <div class="generator-step-list">
            <div v-for="(step, index) in createPocSteps" :key="step.key" class="generator-step-card">
              <div class="generator-step-header">
                <span>请求{{ index + 1 }}</span>
                <a-button
                  danger
                  type="link"
                  size="small"
                  :disabled="createPocSteps.length <= 1"
                  @click="removeCreatePocStep(step.key)"
                >
                  删除
                </a-button>
              </div>
              <a-form-item label="原始 HTTP 请求包" required>
                <a-textarea
                  v-model:value="step.rawRequest"
                  :rows="7"
                  placeholder="GET /path HTTP/1.1&#10;Host: {{Hostname}}&#10;User-Agent: Mozilla/5.0&#10;Cookie: session={{session}}"
                />
              </a-form-item>
            </div>
          </div>
        </div>

        <div class="generator-pane generator-pane--right">
          <div class="generator-section-title">POC 预览</div>
          <CodeViewer v-model="createPocPreviewContent" :readonly="false" class="generator-preview-editor" />
          <div class="generator-preview-footer" v-if="createPocVariableNames.length">
            用户可输入变量：
            <a-tag v-for="variable in createPocVariableNames" :key="variable">{{ variable }}</a-tag>
          </div>
        </div>
      </div>
    </a-modal>

  </PageContainer>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick, computed, reactive, watch, h } from 'vue';
import type { Dayjs } from 'dayjs';
import { useRouter } from 'vue-router';
import { message, Popconfirm } from 'ant-design-vue';
import { DownloadOutlined, PlusOutlined, UpOutlined, DownOutlined, DeleteOutlined, UploadOutlined, EditOutlined, ReloadOutlined, FolderOutlined, FolderOpenOutlined, ShrinkOutlined } from '@ant-design/icons-vue';
import { useTableSelection } from '@/composables/useTableSelection';
import { useTagDisplay } from '@/composables/useTagDisplay';
import PageContainer from '@/components/PageContainer.vue';
import CyberCard from '@/components/CyberCard.vue';
import CodeViewer from '@/components/CodeViewer.vue';
import { getDashboardStats } from '@/api/dashboard';
import { createPoc, createPocCategory as createPocCategoryApi, updatePocCategory as updatePocCategoryApi, deletePocCategory as deletePocCategoryApi, listPocCategories, listPocs, getPocDetail, updatePoc, deletePoc, createPocShare } from '@/api/poc';
import { exportPocs, importPocs } from '@/api/transfer';
import { copyText } from '@/utils/clipboard';
import { downloadBlob, resolveDownloadFilename } from '@/utils/download';
import { getErrorMessage } from '@/utils/error';
import {
  buildCategoryValuePath,
  getCategoryLeafName,
  getCategoryParentPath,
  normalizeCategoryPath,
  pathHasPrefix,
  replacePathPrefix,
} from '@/utils/categoryPath';
import { isRecord } from '@/utils/object';
import { createEditableFieldsFromPoc, createEmptyPocEditableFields, extractEditableFieldsFromSource, type PocEditableFields } from '@/utils/pocInlineEdit';
import { useResizableTableColumns } from '@/utils/tableResizable';
import { createTablePagination } from '@/utils/tableState';
import { getStableTagStyle } from '@/utils/tagColor';
import { formatDateTime } from '@/utils/date';
import { splitNonEmptyLines } from '@/utils/text';
import { usePocGenerator } from './usePocGenerator';
import type { DashboardStats, POC, PocTagStat, PocSeverityStat } from '@/types/api';

const selectedSeverity = ref<string[]>([]);
const selectedSeveritySingle = computed<string | undefined>({
  get: () => selectedSeverity.value[0] || undefined,
  set: (value) => {
    selectedSeverity.value = value ? [value] : [];
  },
});
const selectedTags = ref<string[]>([]);
const dateRange = ref<Dayjs[]>([]);
const loading = ref(false);
const topTags = ref<string[]>([]);
const tagStats = ref<PocTagStat[]>([]);
const sourceOptions = ref<string[]>([]);
const keyword = ref('');
const content = ref('');
const sourceFilter = ref('');
const categoryFilter = ref('');
const categoryFilterPath = ref<string[]>([]);
const categoryTreeExpandedKeys = ref<string[]>([]);
const categoryTreeAutoExpandParent = ref(false);
const sortField = ref('');
const sortOrder = ref('');
const searchExpanded = ref(false);
const exportLoading = ref(false);
const importLoading = ref(false);
const refreshBtnAnimating = ref(false);
const { selectedRowKeys, rowSelection, clearSelection } = useTableSelection();
const batchDeleting = ref(false);
const createModalVisible = ref(false);
const creatingPoc = ref(false);
const createPocCategory = ref('');
const createPocCategoryPath = ref<string[]>([]);
const createCategoryCascaderOpen = ref(false);
const createCategoryEditingNodeValue = ref('');
const createCategoryDraft = ref('');
const categoryRenameEditingValue = ref('');
const categoryRenameDraft = ref('');
const keepCreateCascaderOpenOnce = ref(false);
const creatingCategory = ref(false);
const categoryActionLoading = ref(false);
const categoryOptions = ref<string[]>([]);
const categoryLoading = ref(false);
const hasDashboardTagStats = ref(false);
const router = useRouter();

const TAG_DONUT_RADIUS = 52;
const TAG_DONUT_CIRCUMFERENCE = 2 * Math.PI * TAG_DONUT_RADIUS;
const TAG_DONUT_COLORS = [
  '#1677ff',
  '#475569',
  '#cbd5e1',
];

interface TagDonutDatum extends PocTagStat {
  color: string;
}

interface TagDonutSegment extends TagDonutDatum {
  dashArray: string;
  dashOffset: string;
  percentage: string;
}

const severities = ref([
  { label: 'critical', value: 'critical', color: '#ff4d4f', count: 0 },
  { label: 'high', value: 'high', color: '#fa8c16', count: 0 },
  { label: 'medium', value: 'medium', color: '#1677ff', count: 0 },
  { label: 'low', value: 'low', color: '#52c41a', count: 0 },
  { label: 'info', value: 'info', color: '#94a3b8', count: 0 },
  { label: 'unknown', value: 'unknown', color: '#94a3b8', count: 0 },
]);

let refreshBtnTimer: ReturnType<typeof setTimeout> | null = null;
const tagDonutData = ref<TagDonutDatum[]>([]);
const tagDonutTotal = computed(() => tagDonutData.value.reduce((sum, item) => sum + item.count, 0));
const tagDonutTotalText = computed(() => {
  const total = tagDonutTotal.value;
  if (total >= 10000) {
    const text = (total / 10000).toFixed(1).replace(/\.0$/, '');
    return `${text}万`;
  }
  return String(total);
});
const detailModalVisible = ref(false);
const detailLoading = ref(false);
const detailData = ref<POC | null>(null);
const detailEditing = ref(false);
const detailEditSaving = ref(false);
const detailDeleting = ref(false);
const detailShareCreating = ref(false);
const detailEditSource = ref('');
const detailEditFields = reactive<PocEditableFields>(createEmptyPocEditableFields());

const data = ref<POC[]>([]);
const pagination = ref(createTablePagination(50));
const tablePageTransitionKey = computed(() =>
  `${pagination.value.current}-${pagination.value.pageSize}`
);

const columns = computed(() => [
  { title: 'POC名称', dataIndex: ['info', 'name'], key: 'name' },
  { title: '危害', dataIndex: ['info', 'severity'], key: 'severity', width: 96, align: 'left' },
  { title: 'Tags', dataIndex: ['info', 'tags'], key: 'tags', width: 172 },
  { title: '作者', dataIndex: ['info', 'author'], key: 'author', width: 104 },
  {
    title: '更新日期',
    dataIndex: 'updated_at',
    key: 'updated_at',
    width: 118,
    sorter: true,
    sortDirections: ['descend', 'ascend'],
    sortOrder: sortField.value === 'updated_at' ? (sortOrder.value || null) : null,
  },
]);
const { tableColumns, handleResizeColumn } = useResizableTableColumns(columns);

const detailCurrentSeverity = computed(() => {
  if (!detailData.value) return '';
  return detailEditing.value
    ? (detailEditFields.severity || detailData.value.info?.severity || 'unknown')
    : (detailData.value.info?.severity || 'unknown');
});

const detailCurrentDescription = computed(() => {
  if (!detailData.value) return '';
  return detailEditing.value
    ? (detailEditFields.description || '')
    : (detailData.value.info?.description || '');
});

const parseReferenceText = (text: string) => {
  return splitNonEmptyLines(text);
};

const detailCurrentReferences = computed(() => {
  if (!detailData.value) return [];
  return detailEditing.value
    ? parseReferenceText(detailEditFields.referenceText || '')
    : (detailData.value.info?.reference || []);
});

const applyDetailEditFields = (next: PocEditableFields) => {
  detailEditFields.templateId = next.templateId;
  detailEditFields.name = next.name;
  detailEditFields.author = next.author;
  detailEditFields.severity = next.severity;
  detailEditFields.description = next.description;
  detailEditFields.referenceText = next.referenceText;
};

const tagDisplayLimit = 3;
const { getVisibleTags, getHiddenTagCount, getTagTooltip } = useTagDisplay(tagDisplayLimit);
const selectDropdownAlign = {
  overflow: {
    adjustX: false,
    adjustY: false,
  },
};
const {
  CREATE_POC_SEVERITY_OPTIONS,
  createPocForm,
  createPocSteps,
  createPocPreviewContent,
  createPocVariableNames,
  addCreatePocStep,
  removeCreatePocStep: removeCreatePocStepInternal,
  resetCreatePocGenerator,
} = usePocGenerator();

const CATEGORY_CREATE_PREFIX = '__create__:';

const removeCreatePocStep = (stepKey: string) => {
  if (!removeCreatePocStepInternal(stepKey)) {
    message.warning('至少保留一个步骤');
  }
};

const getCascaderPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.generator-category-cascader') as HTMLElement
    || triggerNode.closest('.ant-form-item-control-input-content') as HTMLElement
    || triggerNode.closest('.ant-modal-content') as HTMLElement
    || document.body;
};

const getToolbarPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.ant-form-item-control-input-content') as HTMLElement
    || triggerNode.closest('.ant-form-item-control') as HTMLElement
    || triggerNode.parentElement as HTMLElement
    || triggerNode.closest('.table-header-toolbar') as HTMLElement
    || document.body;
};

const getGeneratorPopupContainer = (triggerNode: HTMLElement) => {
  return triggerNode.closest('.ant-form-item-control-input-content') as HTMLElement
    || triggerNode.closest('.generator-pane--left') as HTMLElement
    || triggerNode.closest('.ant-modal-content') as HTMLElement
    || document.body;
};

const getRowKey = (record: POC) => record.id;

const toggleSearchPanel = () => {
  searchExpanded.value = !searchExpanded.value;
};

const handleBatchDelete = async () => {
  if (!selectedRowKeys.value.length) {
    message.warning('请先勾选要删除的POC');
    return;
  }
  batchDeleting.value = true;
  try {
    const ids = [...selectedRowKeys.value];
    const results = await Promise.allSettled(ids.map((id) => deletePoc(id)));
    const successCount = results.filter((item) => item.status === 'fulfilled').length;
    const failCount = results.length - successCount;
    if (successCount > 0) {
      message.success(`已删除 ${successCount} 条 POC`);
    }
    if (failCount > 0) {
      message.warning(`${failCount} 条删除失败，请重试`);
    }
    selectedRowKeys.value = [];
    await fetchData();
  } catch (error: unknown) {
    console.error('Batch delete POCs failed', error);
    message.error(getErrorMessage(error, '批量删除失败'));
  } finally {
    batchDeleting.value = false;
  }
};

const openCreateModal = () => {
  resetCreatePocGenerator();
  createPocCategory.value = '';
  createPocCategoryPath.value = [];
  createCategoryCascaderOpen.value = false;
  createCategoryEditingNodeValue.value = '';
  createCategoryDraft.value = '';
  clearRenameCategoryEditing();
  keepCreateCascaderOpenOnce.value = false;
  createModalVisible.value = true;
  void fetchCategoryOptions();
};

const handleCreatePoc = async () => {
  if (!createPocForm.name.trim()) {
    message.warning('请填写漏洞名称');
    return;
  }
  if (!createPocSteps.value.length) {
    message.warning('请至少添加一个请求步骤');
    return;
  }
  const hasInvalidStep = createPocSteps.value.some((step) => !step.rawRequest.trim());
  if (hasInvalidStep) {
    message.warning('原始 HTTP 请求包不能为空');
    return;
  }
  const content = createPocPreviewContent.value.trim();

  creatingPoc.value = true;
  try {
    await createPoc(content, createPocCategory.value);
    message.success('POC 提交成功');
    createModalVisible.value = false;
    pagination.value.current = 1;
    await fetchData();
  } catch (error: unknown) {
    console.error('Create POC failed', error);
    message.error(getErrorMessage(error, '提交失败'));
  } finally {
    creatingPoc.value = false;
  }
};

const normalizeCategoryList = (res: unknown): string[] => {
  const root = isRecord(res) ? res : {};
  const payload = isRecord(root.data) ? root.data : root;
  const items = Array.isArray(payload.items) ? payload.items : [];
  return items
    .map((item: unknown) => String(item ?? '').trim())
    .filter((item: string) => item.length > 0);
};

const applyCategoryOptions = (items: string[]) => {
  const merged = [
    createPocCategory.value.trim(),
    categoryFilter.value.trim(),
    ...items,
  ].filter((item) => item.length > 0);
  categoryOptions.value = Array.from(new Set(merged));
};

const stopCategoryActionEvent = (event: MouseEvent | KeyboardEvent) => {
  event.preventDefault();
  event.stopPropagation();
};

const focusRenameCategoryInlineInput = () => {
  nextTick(() => {
    const editor = document.querySelector<HTMLElement>('.category-rename-editor');
    if (!editor) return;
    editor.focus();
    const selection = window.getSelection();
    if (!selection) return;
    const range = document.createRange();
    range.selectNodeContents(editor);
    range.collapse(false);
    selection.removeAllRanges();
    selection.addRange(range);
  });
};

const syncRenameCategoryEditorText = (value: string) => {
  nextTick(() => {
    const editor = document.querySelector<HTMLElement>('.category-rename-editor');
    if (editor && editor.textContent !== value) {
      editor.textContent = value;
    }
  });
};

const clearRenameCategoryEditing = () => {
  categoryRenameEditingValue.value = '';
  categoryRenameDraft.value = '';
};

const applySelectionAfterCategoryRename = (oldPath: string, newPath: string) => {
  const nextCreatePath = replacePathPrefix(createPocCategory.value, oldPath, newPath);
  if (nextCreatePath !== createPocCategory.value) {
    createPocCategory.value = nextCreatePath;
    createPocCategoryPath.value = buildCategoryValuePath(nextCreatePath);
  }

  const nextFilterPath = replacePathPrefix(categoryFilter.value, oldPath, newPath);
  if (nextFilterPath !== categoryFilter.value) {
    categoryFilter.value = nextFilterPath;
    categoryFilterPath.value = buildCategoryValuePath(nextFilterPath);
    ensureCategoryTreeExpandedByPath(nextFilterPath);
  }
};

const applySelectionAfterCategoryDelete = (path: string) => {
  if (pathHasPrefix(createPocCategory.value, path)) {
    createPocCategory.value = '';
    createPocCategoryPath.value = [];
  }
  if (pathHasPrefix(categoryFilter.value, path)) {
    categoryFilter.value = '';
    categoryFilterPath.value = [];
  }
};

const startRenameCategory = (path: string) => {
  if (categoryActionLoading.value) return;
  clearCreateCategoryEditing();
  categoryRenameEditingValue.value = normalizeCategoryPath(path);
  categoryRenameDraft.value = getCategoryLeafName(path);
  syncRenameCategoryEditorText(categoryRenameDraft.value);
  focusRenameCategoryInlineInput();
};

const handleRenameCategorySubmit = async (rawName?: string) => {
  const oldPath = normalizeCategoryPath(categoryRenameEditingValue.value);
  if (!oldPath) return;
  if (categoryActionLoading.value) return;

  const categoryName = (rawName ?? categoryRenameDraft.value).trim();
  if (!categoryName) {
    message.warning('分类名称不能为空');
    focusRenameCategoryInlineInput();
    return;
  }
  if (categoryName.includes('/')) {
    message.warning('请输入分类名称，不要包含 /');
    focusRenameCategoryInlineInput();
    return;
  }

  const parentPath = getCategoryParentPath(oldPath);
  const newPath = normalizeCategoryPath(parentPath ? `${parentPath}/${categoryName}` : categoryName);
  if (!newPath) {
    message.warning('分类名称不能为空');
    focusRenameCategoryInlineInput();
    return;
  }
  if (newPath === oldPath) {
    clearRenameCategoryEditing();
    return;
  }

  categoryActionLoading.value = true;
  try {
    await updatePocCategoryApi(oldPath, newPath);
    message.success('分类重命名成功');
    applySelectionAfterCategoryRename(oldPath, newPath);
    await fetchCategoryOptions();
    await fetchData();
    clearRenameCategoryEditing();
  } catch (error: unknown) {
    console.error('Update POC category failed', error);
    message.error(getErrorMessage(error, '分类重命名失败'));
    focusRenameCategoryInlineInput();
  } finally {
    categoryActionLoading.value = false;
  }
};

const handleDeleteCategory = async (path: string) => {
  const normalizedPath = normalizeCategoryPath(path);
  if (!normalizedPath) return;
  if (categoryActionLoading.value) return;

  categoryActionLoading.value = true;
  try {
    await deletePocCategoryApi(normalizedPath);
    message.success('分类删除成功');
    applySelectionAfterCategoryDelete(normalizedPath);
    await fetchCategoryOptions();
    await fetchData();
    clearRenameCategoryEditing();
    clearCreateCategoryEditing();
  } catch (error: unknown) {
    console.error('Delete POC category failed', error);
    message.error(getErrorMessage(error, '分类删除失败'));
  } finally {
    categoryActionLoading.value = false;
  }
};

const renderCategoryOptionLabel = (path: string, label: string) => {
  const normalizedPath = normalizeCategoryPath(path);
  if (categoryRenameEditingValue.value === normalizedPath) {
    return h('span', {
      class: 'category-rename-editor',
      contenteditable: String(!categoryActionLoading.value),
      spellcheck: 'false',
      tabindex: 0,
      onVnodeMounted: () => {
        syncRenameCategoryEditorText(categoryRenameDraft.value);
      },
      onInput: (event: Event) => {
        categoryRenameDraft.value = (event.target as HTMLElement).textContent || '';
      },
      onMousedown: (event: MouseEvent) => {
        stopCategoryActionEvent(event);
      },
      onClick: (event: MouseEvent) => {
        stopCategoryActionEvent(event);
      },
      onKeydown: (event: KeyboardEvent) => {
        event.stopPropagation();
        if (event.key === 'Enter') {
          event.preventDefault();
          const text = (event.currentTarget as HTMLElement).textContent || '';
          void handleRenameCategorySubmit(text);
        }
        if (event.key === 'Escape') {
          event.preventDefault();
          clearRenameCategoryEditing();
        }
      },
    });
  }

  return h('span', { class: 'category-node-wrap' }, [
    h('span', { class: 'category-node-text' }, label),
    h('span', { class: 'category-node-actions' }, [
      h(EditOutlined, {
        class: 'category-action-icon',
        onMousedown: (event: MouseEvent) => {
          stopCategoryActionEvent(event);
        },
        onClick: (event: MouseEvent) => {
          stopCategoryActionEvent(event);
          startRenameCategory(normalizedPath);
        },
      }),
      h(
        Popconfirm,
        {
          title: `确认删除分类「${normalizedPath}」？`,
          okText: '确认',
          cancelText: '取消',
          onConfirm: () => {
            void handleDeleteCategory(normalizedPath);
          },
        },
        {
          default: () => h(DeleteOutlined, {
            class: 'category-action-icon category-action-icon--danger',
            onMousedown: (event: MouseEvent) => {
              stopCategoryActionEvent(event);
            },
            onClick: (event: MouseEvent) => {
              stopCategoryActionEvent(event);
            },
          }),
        }
      ),
    ]),
  ]);
};

interface CategoryCascaderOption {
  label: unknown;
  value: string;
  children?: CategoryCascaderOption[];
  isLeaf?: boolean;
  sortLabel?: string;
}

interface CategoryTreeData {
  title: unknown;
  key: string;
  children?: CategoryTreeData[];
  sortLabel?: string;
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

interface CategoryTreeSelectInfo {
  node?: {
    key?: string | number;
    children?: unknown[];
  };
}

interface CategoryTreeSwitcherIconProps {
  expanded?: boolean;
  isLeaf?: boolean;
}

const buildCategoryCascaderOptions = (categories: string[]): CategoryCascaderOption[] => {
  const root: CategoryCascaderOption[] = [];
  const nodeMap = new Map<string, CategoryCascaderOption>();
  const normalized = categories
    .map((item) => item.trim())
    .filter((item) => item.length > 0);

  normalized.forEach((categoryPath) => {
    const segments = categoryPath
      .split('/')
      .map((segment) => segment.trim())
      .filter((segment) => segment.length > 0);
    if (!segments.length) return;

    let currentPath = '';
    let parentPath = '';
    segments.forEach((segment) => {
      currentPath = currentPath ? `${currentPath}/${segment}` : segment;
      let node = nodeMap.get(currentPath);
      if (!node) {
        node = {
          label: segment,
          value: currentPath,
          children: [],
          sortLabel: segment,
        };
        nodeMap.set(currentPath, node);
        if (!parentPath) {
          root.push(node);
        } else {
          const parent = nodeMap.get(parentPath);
          if (parent) {
            parent.children = parent.children || [];
            parent.children.push(node);
          }
        }
      }
      parentPath = currentPath;
    });
  });

  const finalize = (nodes: CategoryCascaderOption[]) => {
    nodes.sort((a, b) => {
      const left = a.sortLabel || getCategoryLeafName(a.value);
      const right = b.sortLabel || getCategoryLeafName(b.value);
      return left.localeCompare(right, 'zh-Hans-CN');
    });
    nodes.forEach((node) => {
      if (node.children?.length) {
        finalize(node.children);
      } else {
        delete node.children;
      }
    });
  };

  finalize(root);
  return root;
};

const buildCategoryTreeData = (categories: string[]): CategoryTreeData[] => {
  const root: CategoryTreeData[] = [];
  const nodeMap = new Map<string, CategoryTreeData>();
  const normalized = categories
    .map((item) => item.trim())
    .filter((item) => item.length > 0);

  normalized.forEach((categoryPath) => {
    const segments = categoryPath
      .split('/')
      .map((segment) => segment.trim())
      .filter((segment) => segment.length > 0);
    if (!segments.length) return;

    let currentPath = '';
    let parentPath = '';
    segments.forEach((segment) => {
      currentPath = currentPath ? `${currentPath}/${segment}` : segment;
      let node = nodeMap.get(currentPath);
      if (!node) {
        node = {
          title: renderCategoryOptionLabel(currentPath, segment),
          key: currentPath,
          children: [],
          sortLabel: segment,
        };
        nodeMap.set(currentPath, node);
        if (!parentPath) {
          root.push(node);
        } else {
          const parent = nodeMap.get(parentPath);
          if (parent) {
            parent.children = parent.children || [];
            parent.children.push(node);
          }
        }
      }
      parentPath = currentPath;
    });
  });

  const finalize = (nodes: CategoryTreeData[]) => {
    nodes.sort((a, b) => {
      const left = a.sortLabel || getCategoryLeafName(a.key);
      const right = b.sortLabel || getCategoryLeafName(b.key);
      return left.localeCompare(right, 'zh-Hans-CN');
    });
    nodes.forEach((node) => {
      if (node.children?.length) {
        finalize(node.children);
      } else {
        delete node.children;
      }
    });
  };

  finalize(root);
  return root;
};

const categoryFilterTreeData = computed(() => buildCategoryTreeData(categoryOptions.value));

const categoryTreeSelectedKeys = computed(() => (
  categoryFilter.value ? [categoryFilter.value] : []
));

const renderCategoryTreeSwitcherIcon = (props: CategoryTreeSwitcherIconProps) => {
  if (props.isLeaf) {
    return h('span', { class: 'category-tree-switcher-placeholder' });
  }
  return props.expanded
    ? h(FolderOpenOutlined, { class: 'category-tree-switcher-folder' })
    : h(FolderOutlined, { class: 'category-tree-switcher-folder' });
};

const ensureCategoryTreeExpandedByPath = (path: string) => {
  const normalized = normalizeCategoryPath(path);
  if (!normalized) return;
  const parentKeys = buildCategoryValuePath(normalized).slice(0, -1);
  if (!parentKeys.length) return;
  const merged = new Set([...categoryTreeExpandedKeys.value, ...parentKeys]);
  categoryTreeExpandedKeys.value = Array.from(merged);
};

const categoryCascaderOptions = computed(() => buildCategoryCascaderOptions(categoryOptions.value));
const getCreateNodeValue = (parentPath: string) => `${CATEGORY_CREATE_PREFIX}${parentPath}`;

const isCreateNodeValue = (value: string) => value.startsWith(CATEGORY_CREATE_PREFIX);

const getCreateNodeParentPath = (value: string) => normalizeCategoryPath(value.slice(CATEGORY_CREATE_PREFIX.length));

const focusCreateCategoryInlineInput = () => {
  nextTick(() => {
    const editor = document.querySelector<HTMLElement>(
      '.create-category-cascader-popup .create-category-inline-editor'
    );
    if (!editor) return;
    editor.focus();
    const selection = window.getSelection();
    if (!selection) return;
    const range = document.createRange();
    range.selectNodeContents(editor);
    range.collapse(false);
    selection.removeAllRanges();
    selection.addRange(range);
  });
};

const syncInlineEditorText = (value: string) => {
  nextTick(() => {
    const editor = document.querySelector<HTMLElement>(
      '.create-category-cascader-popup .create-category-inline-editor'
    );
    if (editor && editor.textContent !== value) {
      editor.textContent = value;
    }
  });
};

const clearCreateCategoryEditing = () => {
  createCategoryEditingNodeValue.value = '';
  createCategoryDraft.value = '';
  keepCreateCascaderOpenOnce.value = false;
};

const handleCreateCategorySubmit = async (rawName?: string) => {
  const editNodeValue = createCategoryEditingNodeValue.value;
  if (!isCreateNodeValue(editNodeValue)) return;

  const categoryName = (rawName ?? createCategoryDraft.value).trim();
  if (!categoryName) {
    message.warning('分类名称不能为空');
    focusCreateCategoryInlineInput();
    return;
  }
  if (categoryName.includes('/')) {
    message.warning('请输入分类名称，不要包含 /');
    focusCreateCategoryInlineInput();
    return;
  }

  const parentPath = getCreateNodeParentPath(editNodeValue);
  const targetPath = normalizeCategoryPath(parentPath ? `${parentPath}/${categoryName}` : categoryName);
  const ok = await createCategoryWithPath(targetPath);
  if (ok) {
    clearCreateCategoryEditing();
    return;
  }
  focusCreateCategoryInlineInput();
};

const renderCreateNodeLabel = (parentPath: string) => {
  const nodeValue = getCreateNodeValue(parentPath);
  if (createCategoryEditingNodeValue.value !== nodeValue) {
    return h('span', { class: 'create-category-node-label' }, '+ 新增分类');
  }

  return h('span', {
    class: 'create-category-inline-editor',
    contenteditable: String(!creatingCategory.value),
    spellcheck: 'false',
    tabindex: 0,
    onVnodeMounted: () => {
      syncInlineEditorText('');
    },
    onInput: (event: Event) => {
      createCategoryDraft.value = (event.target as HTMLElement).textContent || '';
    },
    onMousedown: (event: MouseEvent) => {
      event.stopPropagation();
    },
    onClick: (event: MouseEvent) => {
      event.stopPropagation();
    },
    onKeydown: (event: KeyboardEvent) => {
      event.stopPropagation();
      if (event.key === 'Enter') {
        event.preventDefault();
        const text = (event.currentTarget as HTMLElement).textContent || '';
        void handleCreateCategorySubmit(text);
      }
    },
  });
};

const buildCreateNode = (parentPath: string): CategoryCascaderOption => ({
  label: renderCreateNodeLabel(parentPath),
  value: getCreateNodeValue(parentPath),
  isLeaf: true,
});

const attachCreateNode = (nodes: CategoryCascaderOption[]): CategoryCascaderOption[] => {
  return nodes.map((node) => {
    const childNodes = node.children?.length ? attachCreateNode(node.children) : [];
    return {
      label: node.label,
      value: node.value,
      children: [...childNodes, buildCreateNode(node.value)],
    };
  });
};

const categoryCreateCascaderOptions = computed(() => {
  const options = attachCreateNode(categoryCascaderOptions.value);
  return [...options, buildCreateNode('')];
});

const fetchCategoryOptions = async (keyword = '') => {
  categoryLoading.value = true;
  try {
    const res = await listPocCategories(keyword);
    applyCategoryOptions(normalizeCategoryList(res));
  } catch (error) {
    console.error('Failed to fetch POC categories', error);
  } finally {
    categoryLoading.value = false;
  }
};

const collapseAllCategoryTree = () => {
  categoryTreeExpandedKeys.value = [];
  categoryTreeAutoExpandParent.value = false;
};

const handleCategoryTreeSelect = (
  selectedKeys: (string | number)[],
  info: CategoryTreeSelectInfo,
) => {
  const selectedPath = selectedKeys.length
    ? normalizeCategoryPath(String(selectedKeys[0]))
    : '';
  const fallbackPath = info?.node?.key !== undefined
    ? normalizeCategoryPath(String(info.node.key))
    : '';
  const path = selectedPath || fallbackPath;
  const hasChildren = Array.isArray(info?.node?.children) && info.node.children.length > 0;
  if (path && hasChildren) {
    const expanded = new Set(categoryTreeExpandedKeys.value);
    if (expanded.has(path)) {
      expanded.delete(path);
    } else {
      expanded.add(path);
    }
    categoryTreeExpandedKeys.value = Array.from(expanded);
    categoryTreeAutoExpandParent.value = false;
  }
  const shouldRefresh = path !== categoryFilter.value;
  categoryFilter.value = path;
  categoryFilterPath.value = path ? buildCategoryValuePath(path) : [];
  ensureCategoryTreeExpandedByPath(path);
  clearRenameCategoryEditing();
  if (shouldRefresh) {
    pagination.value.current = 1;
    fetchData();
  }
};

const handleCategoryTreeExpand = (expandedKeys: (string | number)[]) => {
  categoryTreeExpandedKeys.value = expandedKeys.map((key) => String(key));
  categoryTreeAutoExpandParent.value = false;
};

const handleCreateCategoryChange = (value: string[]) => {
  const path = Array.isArray(value) ? value : [];
  if (!path.length) {
    createPocCategoryPath.value = [];
    createPocCategory.value = '';
    clearCreateCategoryEditing();
    clearRenameCategoryEditing();
    return;
  }

  const lastValue = String(path[path.length - 1] || '');
  if (!isCreateNodeValue(lastValue)) {
    createPocCategoryPath.value = path;
    createPocCategory.value = normalizeCategoryPath(lastValue);
    clearCreateCategoryEditing();
    clearRenameCategoryEditing();
    return;
  }

  const parentPath = getCreateNodeParentPath(lastValue);
  clearRenameCategoryEditing();
  createPocCategoryPath.value = parentPath ? buildCategoryValuePath(parentPath) : [];
  createPocCategory.value = parentPath;
  createCategoryEditingNodeValue.value = lastValue;
  createCategoryDraft.value = '';
  syncInlineEditorText('');
  keepCreateCascaderOpenOnce.value = true;
  createCategoryCascaderOpen.value = true;
  focusCreateCategoryInlineInput();
};

const handleCreateCategoryDropdownVisibleChange = (open: boolean) => {
  if (!open && keepCreateCascaderOpenOnce.value) {
    keepCreateCascaderOpenOnce.value = false;
    createCategoryCascaderOpen.value = true;
    focusCreateCategoryInlineInput();
    return;
  }
  createCategoryCascaderOpen.value = open;
  if (!open) {
    clearCreateCategoryEditing();
    clearRenameCategoryEditing();
  }
};

const selectCreatedCategory = (path: string) => {
  createPocCategory.value = path;
  createPocCategoryPath.value = buildCategoryValuePath(path);
};

const createCategoryWithPath = async (rawPath: string) => {
  const path = normalizeCategoryPath(rawPath);
  if (!path) {
    return false;
  }
  if (creatingCategory.value) {
    return false;
  }

  const exists = categoryOptions.value.some((item) => normalizeCategoryPath(item) === path);
  if (exists) {
    selectCreatedCategory(path);
    return true;
  }

  creatingCategory.value = true;
  try {
    const res = await createPocCategoryApi(path);
    const payload: Record<string, unknown> = isRecord(res) ? res : {};
    const item = (payload.item && typeof payload.item === 'object') ? (payload.item as Record<string, unknown>) : {};
    const finalPath = normalizeCategoryPath(String(item.path ?? path));
    message.success('分类创建成功');
    await fetchCategoryOptions();
    selectCreatedCategory(finalPath);
    return true;
  } catch (error: unknown) {
    console.error('Create POC category failed', error);
    message.error(getErrorMessage(error, '分类创建失败'));
    return false;
  } finally {
    creatingCategory.value = false;
  }
};

const buildPocQueryParams = (withPagination = true) => {
  const params: Record<string, unknown> = {};
  if (withPagination) {
    params.page = pagination.value.current;
    params.page_size = pagination.value.pageSize;
  }
  if (keyword.value.trim()) params.keyword = keyword.value.trim();
  if (content.value.trim()) params.content = content.value.trim();
  if (sourceFilter.value && sourceFilter.value.trim()) {
    params.source = sourceFilter.value.trim();
  }
  if (categoryFilter.value && categoryFilter.value.trim()) {
    params.category = categoryFilter.value.trim();
  }
  if (selectedSeverity.value.length) params.severity = selectedSeverity.value.join(',');
  if (selectedTags.value.length) params.tags = selectedTags.value.join(',');
  if (dateRange.value?.length === 2) {
    const [start, end] = dateRange.value;
    params.start_date = start?.format ? start.format('YYYY-MM-DD') : start;
    params.end_date = end?.format ? end.format('YYYY-MM-DD') : end;
  }
  if (sortField.value) params.sort_field = sortField.value;
  if (sortOrder.value) params.sort_order = sortOrder.value;
  return params;
};

const handleExport = async () => {
  if (!selectedRowKeys.value.length) {
    message.warning('请先勾选要导出的POC');
    return;
  }

  exportLoading.value = true;
  try {
    const response = await exportPocs(selectedRowKeys.value);
    const blob = response.data;
    const fallback = `pocs-export-${new Date().toISOString().slice(0, 10)}.zip`;
    const fileName = resolveDownloadFilename(response.headers as Record<string, unknown>, fallback);
    downloadBlob(blob, fileName);
    message.success('导出成功');
  } catch (error: unknown) {
    console.error('Export POCs failed', error);
    message.error(getErrorMessage(error, '导出失败'));
  } finally {
    exportLoading.value = false;
  }
};

const handleImportPocs = async (options: UploadRequestOptions) => {
  const file = options.file;
  if (!file) {
    message.error('未获取到导入文件');
    options.onError?.(new Error('file is required'));
    return;
  }

  const filename = file.name.toLowerCase();
  if (!filename.endsWith('.zip')) {
    message.warning('POC 导入仅支持 .zip 文件');
    options.onError?.(new Error('invalid file type'));
    return;
  }

  const formData = new FormData();
  formData.append('file', file);

  importLoading.value = true;
  try {
    const res = await importPocs(formData);
    message.success('导入成功');
    options.onSuccess?.(res);
    pagination.value.current = 1;
    await fetchData();
    await loadDashboardStats();
  } catch (error: unknown) {
    console.error('Import POCs failed', error);
    message.error(getErrorMessage(error, '导入失败'));
    options.onError?.(new Error(getErrorMessage(error, '导入失败')));
  } finally {
    importLoading.value = false;
  }
};

const tagStatsView = computed(() => {
  const baseItems = tagStats.value.length
    ? tagStats.value
    : topTags.value.map((tag) => ({ tag, count: 0 }));
  const map = new Map<string, number>();
  baseItems.forEach((item) => {
    if (!item?.tag) return;
    const key = item.tag.trim();
    if (!key) return;
    const nextCount = typeof item.count === 'number' ? item.count : 0;
    map.set(key, Math.max(map.get(key) || 0, nextCount));
  });
  return Array.from(map, ([tag, count]) => ({ tag, count }));
});

const severityStatsView = computed(() => {
  return severities.value.map((item) => ({
    ...item,
    count: typeof item.count === 'number' ? item.count : 0,
  }));
});

const isTagsChartEmpty = computed(() => {
  return tagDonutData.value.length === 0;
});

const formatDonutNumber = (value: number) => Number(value.toFixed(3)).toString();

const formatTagDonutPercent = (value: number) => {
  const total = tagDonutTotal.value;
  if (!total) return '0%';
  const percent = (value / total) * 100;
  if (percent > 0 && percent < 1) return '<1%';
  return `${Math.round(percent)}%`;
};

const tagDonutSegments = computed<TagDonutSegment[]>(() => {
  const total = tagDonutTotal.value;
  if (!total) return [];
  let offset = 0;
  const gap = tagDonutData.value.length > 1 ? 1.4 : 0;
  return tagDonutData.value.map((item) => {
    const rawDash = (item.count / total) * TAG_DONUT_CIRCUMFERENCE;
    const visibleDash = Math.max(rawDash - gap, Math.min(rawDash, 1.1));
    const segment = {
      ...item,
      dashArray: `${formatDonutNumber(visibleDash)} ${formatDonutNumber(Math.max(TAG_DONUT_CIRCUMFERENCE - visibleDash, 0))}`,
      dashOffset: formatDonutNumber(-offset),
      percentage: formatTagDonutPercent(item.count),
    };
    offset += rawDash;
    return segment;
  });
});

const loadDashboardStats = async () => {
  try {
    const res = await getDashboardStats();
    const payload = res as Partial<DashboardStats>;
    applySeverityStats(payload.poc_severity_stats || []);
    applyTagStats(payload.poc_tag_stats || []);
  } catch (error) {
    console.error('Failed to load dashboard stats', error);
  }
};

const fetchData = async () => {
  loading.value = true;
  try {
    const params = buildPocQueryParams(true);
    const res = await listPocs({
      ...params,
    });
    data.value = res.items || [];
    pagination.value.total = Number(res.total || 0);
    updateTopTags(res);
    updateSourceOptions(res);
  } catch (error) {
    console.error('Failed to fetch POCs', error);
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

const handleReset = () => {
  keyword.value = '';
  content.value = '';
  sourceFilter.value = '';
  categoryFilter.value = '';
  categoryFilterPath.value = [];
  clearRenameCategoryEditing();
  selectedSeverity.value = [];
  selectedTags.value = [];
  dateRange.value = [];
  sortField.value = '';
  sortOrder.value = '';
  pagination.value.current = 1;
  fetchData();
};

const handleToolbarRefresh = () => {
  refreshBtnAnimating.value = true;
  if (refreshBtnTimer) {
    clearTimeout(refreshBtnTimer);
    refreshBtnTimer = null;
  }
  refreshBtnTimer = setTimeout(() => {
    refreshBtnAnimating.value = false;
    refreshBtnTimer = null;
  }, 720);
  handleReset();
};

const getSeverityText = (sev: string) => {
  return sev || '-';
};

const getSeverityTagColor = (sev?: string) => {
  const map: Record<string, string> = {
    critical: 'red',
    high: 'orange',
    medium: 'blue',
    low: 'green',
    info: 'default',
    unknown: 'default',
  };
  return map[sev || ''] || 'default';
};

const handleSeverityToggle = (value: string) => {
  if (selectedSeverity.value.includes(value)) {
    selectedSeverity.value = selectedSeverity.value.filter((item) => item !== value);
  } else {
    selectedSeverity.value = [...selectedSeverity.value, value];
  }
  handleSearch();
};

const loadDetailById = async (id: string) => {
  const res = await getPocDetail(id);
  detailData.value = res as POC;
};

const handleDetail = async (record: POC) => {
  if (!record?.id) {
    message.error('无效的POC ID');
    return;
  }
  detailEditing.value = false;
  detailModalVisible.value = true;
  detailLoading.value = true;
  detailData.value = null;
  try {
    await loadDetailById(record.id);
  } catch (error) {
    console.error('Failed to fetch POC detail', error);
    message.error(getErrorMessage(error, '网络错误，无法获取详情'));
  } finally {
    detailLoading.value = false;
  }
};

const openDetailEdit = () => {
  if (!detailData.value) {
    message.warning('暂无可编辑POC');
    return;
  }
  applyDetailEditFields(createEditableFieldsFromPoc(detailData.value));
  detailEditSource.value = detailData.value.raw_content || '';
  detailEditing.value = true;
};

const cancelDetailEdit = () => {
  detailEditing.value = false;
};

const handleDeleteDetailPoc = async () => {
  if (!detailData.value?.id) return;
  detailDeleting.value = true;
  try {
    await deletePoc(detailData.value.id);
    message.success('POC 删除成功');
    detailModalVisible.value = false;
    detailData.value = null;
    detailEditing.value = false;
    await fetchData();
  } catch (error: unknown) {
    console.error('Failed to delete POC detail', error);
    message.error(getErrorMessage(error, '删除失败'));
  } finally {
    detailDeleting.value = false;
  }
};

const handleCreateDetailShare = async () => {
  if (!detailData.value?.id) {
    message.warning('暂无可分享的POC');
    return;
  }

  detailShareCreating.value = true;
  try {
    const res = await createPocShare(detailData.value.id, {
      expire_hours: 6,
      frontend_base_url: window.location.origin,
    });
    await copyText(res.share_url);
    message.success(`分享链接已复制，有效期至 ${formatDateTime(res.expires_at)}`);
  } catch (error: unknown) {
    console.error('Failed to create POC share', error);
    message.error(getErrorMessage(error, '生成分享链接失败'));
  } finally {
    detailShareCreating.value = false;
  }
};

const handleDetailEditSave = async () => {
  if (!detailData.value?.id) return;
  if (!detailEditSource.value.trim()) {
    message.warning('POC 源码不能为空');
    return;
  }

  if (!extractEditableFieldsFromSource(detailEditSource.value)) {
    message.error('源码 YAML 格式错误，请修复后重试');
    return;
  }

  const finalSource = detailEditSource.value.trim();
  detailEditSaving.value = true;
  try {
    await updatePoc(detailData.value.id, finalSource);
    message.success('POC 更新成功');
    detailEditing.value = false;
    detailLoading.value = true;
    await loadDetailById(detailData.value.id);
    await fetchData();
  } catch (error: unknown) {
    console.error('Failed to update POC detail', error);
    message.error(getErrorMessage(error, '保存失败'));
  } finally {
    detailEditSaving.value = false;
    detailLoading.value = false;
  }
};

watch(
  detailEditSource,
  (value) => {
    if (!detailEditing.value) return;
    const next = extractEditableFieldsFromSource(value);
    if (!next) return;
    applyDetailEditFields(next);
  }
);

watch(
  categoryFilterTreeData,
  () => {
    if (categoryFilter.value) {
      ensureCategoryTreeExpandedByPath(categoryFilter.value);
    }
  },
  { immediate: true }
);

const handleCloseDetailModal = () => {
  detailEditing.value = false;
  detailEditSaving.value = false;
  detailDeleting.value = false;
  detailShareCreating.value = false;
  detailEditSource.value = '';
};

const handleOpenInNewTab = () => {
  if (!detailData.value?.id) {
    message.warning('暂无可打开的POC详情');
    return;
  }
  const routeUrl = router.resolve({ name: 'POCDetail', params: { id: detailData.value.id } });
  window.open(routeUrl.href, '_blank');
};

const normalizeTagList = (tags: unknown) => {
  if (!tags) return [];
  if (Array.isArray(tags)) {
    return tags
      .filter((tag) => typeof tag === 'string')
      .map((tag) => tag.trim())
      .filter((tag) => tag.length > 0);
  }
  if (isRecord(tags)) {
    return Object.entries(tags)
      .filter(([, count]) => typeof count === 'number')
      .sort((a, b) => (b[1] as number) - (a[1] as number))
      .map(([tag]) => tag);
  }
  return [];
};

const buildTopTagStatsFromItems = (items: POC[], limit = 10): PocTagStat[] => {
  const counts: Record<string, number> = {};
  items.forEach((item) => {
    const tags = item.info?.tags || [];
    tags.forEach((tag) => {
      if (!tag) return;
      const key = tag.trim();
      if (!key) return;
      counts[key] = (counts[key] || 0) + 1;
    });
  });
  return Object.entries(counts)
    .sort((a, b) => b[1] - a[1])
    .slice(0, limit)
    .map(([tag, count]) => ({ tag, count }));
};

const updateTopTags = (payload: unknown) => {
  const block = isRecord(payload) ? payload : {};
  const listStats = normalizeTagStats(block.top_tags ?? block.tags ?? block.tag_stats);
  const derivedStats = buildTopTagStatsFromItems(Array.isArray(block.items) ? (block.items as POC[]) : []);
  const fallbackStats = listStats.length ? listStats : derivedStats;

  if (!hasDashboardTagStats.value) {
    tagStats.value = fallbackStats;
    nextTick(() => {
      requestAnimationFrame(() => {
        renderTagsPieChart(tagStats.value);
      });
    });
  }

  const activeStats = hasDashboardTagStats.value ? tagStats.value : fallbackStats;
  const tagSource = activeStats.map((item) => item.tag);
  topTags.value = Array.from(new Set([...tagSource, ...selectedTags.value]));
};

const normalizeTagStats = (stats: unknown): PocTagStat[] => {
  if (Array.isArray(stats)) {
    return stats
      .map((item: unknown) => {
        if (typeof item === 'string') {
          return { tag: item.trim(), count: 1 };
        }
        const row = isRecord(item) ? item : {};
        return {
          tag: String(row.tag ?? '').trim(),
          count: Number(row.count ?? 0),
        };
      })
      .filter((item) => item.tag && item.count > 0);
  }
  if (stats && typeof stats === 'object') {
    return Object.entries(stats as Record<string, unknown>)
      .map(([tag, count]) => ({
        tag: tag.trim(),
        count: Number(count ?? 0),
      }))
      .filter((item) => item.tag && item.count > 0);
  }
  return [];
};

const applyTagStats = (stats: unknown) => {
  const normalized = normalizeTagStats(stats)
    .sort((a, b) => b.count - a.count)
    .slice(0, 10);
  if (!normalized.length) {
    hasDashboardTagStats.value = false;
    tagStats.value = [];
    renderTagsPieChart([]);
    return;
  }
  hasDashboardTagStats.value = true;
  const limitedStats = normalized;
  tagStats.value = limitedStats;
  const tags = limitedStats
    .map((item) => item.tag)
    .filter((tag) => typeof tag === 'string' && tag.trim().length > 0)
    .map((tag) => tag.trim());
  topTags.value = Array.from(new Set([...tags, ...selectedTags.value]));
  nextTick(() => {
    requestAnimationFrame(() => {
      renderTagsPieChart(tagStats.value);
    });
  });
};

const applySeverityStats = (stats: PocSeverityStat[]) => {
  if (!stats.length) return;
  const map = new Map(stats.map((item) => [item.severity, item.count]));
  severities.value = severities.value.map((item) => ({
    ...item,
    count: map.get(item.value) ?? 0,
  }));
};

const renderTagsPieChart = (stats: PocTagStat[]) => {
  tagDonutData.value = stats
    .map((item) => ({
      tag: String(item?.tag || '').trim(),
      count: Number(item?.count || 0),
    }))
    .filter((item) => item.tag && Number.isFinite(item.count) && item.count > 0)
    .sort((a, b) => b.count - a.count || a.tag.localeCompare(b.tag))
    .slice(0, 10)
    .map((item, index) => ({
      ...item,
      color: TAG_DONUT_COLORS[index % TAG_DONUT_COLORS.length],
    }));
};

const buildSourceOptionsFromItems = (items: unknown[]) => {
  const sources = items
    .map((item) => {
      const row = isRecord(item) ? item : {};
      const info = isRecord(row.info) ? row.info : {};
      return row.source ?? info.source;
    })
    .filter((source) => typeof source === 'string')
    .map((source) => source.trim())
    .filter((source) => source.length > 0);
  return Array.from(new Set(sources));
};

const updateSourceOptions = (payload: unknown) => {
  const block = isRecord(payload) ? payload : {};
  const apiSources = normalizeTagList(
    block.sources ?? block.source_options ?? block.source_list
  );
  const derivedSources = apiSources.length
    ? apiSources
    : buildSourceOptionsFromItems(Array.isArray(block.items) ? block.items : []);
  if (!derivedSources.length && sourceOptions.value.length) return;
  const merged = new Set(
    [...derivedSources, sourceFilter.value].filter(
      (item) => typeof item === 'string' && item.trim().length > 0
    )
  );
  sourceOptions.value = Array.from(merged);
};

const handleTagToggle = (tag: string) => {
  if (selectedTags.value.includes(tag)) {
    selectedTags.value = selectedTags.value.filter((item) => item !== tag);
  } else {
    selectedTags.value = [...selectedTags.value, tag];
  }
  handleSearch();
};

const handleTableTagFilter = (tag: string) => {
  const normalizedTag = String(tag || '').trim();
  if (!normalizedTag) return;
  if (!selectedTags.value.includes(normalizedTag)) {
    selectedTags.value = [...selectedTags.value, normalizedTag];
  }
  searchExpanded.value = true;
  pagination.value.current = 1;
  fetchData();
};

onMounted(() => {
  const init = async () => {
    await loadDashboardStats();
    await fetchCategoryOptions();
    await fetchData();
  };
  init();
});

onBeforeUnmount(() => {
  if (refreshBtnTimer) {
    clearTimeout(refreshBtnTimer);
    refreshBtnTimer = null;
  }
});
</script>

<style lang="scss" scoped>
.poc-layout {
  display: flex;
  gap: 20px;
  height: 100%;
  align-items: flex-start;

  .filter-sidebar {
    width: 280px;
    flex-shrink: 0;

    .sidebar-card {
      :deep(.card-body) { padding: 16px; }
      
      .sidebar-section {
        .section-subtitle {
          font-size: 13px;
          font-weight: 600;
          color: $text-color;
          margin-bottom: 12px;
          display: flex;
          align-items: center;
          &::before {
            content: '';
            width: 3px;
            height: 14px;
            background: $primary-color;
            margin-right: 8px;
            border-radius: 2px;
          }
        }
        
        .tag-rank {
          display: flex;
          flex-direction: column;
          gap: 2px;
        }

        .tag-rank-item {
          width: 100%;
          display: flex;
          align-items: flex-start;
          justify-content: space-between;
          gap: 12px;
          padding: 2px 10px;
          border-radius: $card-radius;
          background: #fff;
          text-align: left;
        }

        .tag-count {
          font-size: 12px;
          color: $text-color-secondary;
          flex-shrink: 0;
          min-width: 24px;
          text-align: right;
        }

        .severity-label {
          font-size: 13px;
          font-weight: 600;
          line-height: 1.2;
          display: block;
          word-break: break-word;
          overflow-wrap: anywhere;
        }

        .tag-checkbox {
          display: flex;
          align-items: center;
          gap: 8px;
          flex: 1;
          min-width: 0;

          :deep(.ant-tag) {
            margin-inline-end: 0;
            margin-bottom: 0;
          }
        }

        .sidebar-tag {
          margin-inline-end: 0;
        }

        .category-tree-panel {
          border: 0;
          background: transparent;
          border-radius: 0;
          padding: 0;
          box-shadow: none;

        .category-tree-toolbar {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 8px;
            margin-bottom: 6px;
            padding: 4px 0;
            background: transparent;

            .category-tree-title {
              flex-shrink: 0;
              font-size: 13px;
              font-weight: 700;
              color: $primary-color;
              letter-spacing: 0.02em;
            }

            .category-tree-icon-btn {
              width: 22px;
              min-width: 22px;
              height: 22px;
              padding: 0;
              color: $text-color-secondary;
            }

            .category-tree-icon-btn:hover {
              color: $primary-color;
              background: rgba($primary-color, 0.1);
            }
          }

          .category-filter-tree {
            max-height: 248px;
            overflow: auto;
            padding: 0 2px 2px 0;
            border-radius: 0;
            background: transparent;

            :deep(.ant-tree) {
              background: transparent;
            }

            :deep(.ant-tree-treenode) {
              padding-block: 1px;
              transition: transform 0.16s ease;
            }

            :deep(.ant-tree-switcher) {
              color: $text-color-secondary;
              transition: color 0.2s ease;
            }

            :deep(.category-tree-switcher-folder) {
              font-size: 14px;
              color: $text-color-secondary;
              transition: transform 0.2s ease, color 0.2s ease;
            }

            :deep(.ant-tree-treenode-switcher-open .category-tree-switcher-folder) {
              transform: translateY(-0.5px) scale(1.03);
              color: $primary-color;
            }

            :deep(.category-tree-switcher-placeholder) {
              width: 14px;
              display: inline-block;
            }

            :deep(.ant-tree-node-content-wrapper) {
              min-height: 34px;
              line-height: 32px;
              border-radius: 4px;
              border: 0;
              padding-inline: 11px;
              transition: background-color 0.2s ease, color 0.2s ease;
              color: $text-color-secondary;
              position: relative;
            }

            :deep(.ant-tree-title) {
              max-width: 100%;
            }

            :deep(.ant-tree-node-content-wrapper:hover) {
              background: $surface-bg-soft;
            }

            :deep(.ant-tree-node-content-wrapper.ant-tree-node-selected) {
              background: rgba($primary-color, 0.12);
              color: $primary-color;
            }

            :deep(.ant-tree-node-content-wrapper.ant-tree-node-selected::before) {
              content: '';
              position: absolute;
              left: 0;
              top: 4px;
              bottom: 4px;
              width: 3px;
              border-radius: 2px;
              background: $primary-color;
            }

            :deep(.ant-tree-switcher:hover) {
              color: $primary-color;
            }

            :deep(.ant-tree-treenode-switcher-open) {
              animation: category-node-open 0.16s ease;
            }

            :deep(.ant-tree-indent-unit) {
              position: relative;
            }

            :deep(.ant-tree-indent-unit::after) {
              content: '';
              position: absolute;
              inset: 6px auto 6px 50%;
              width: 1px;
              background: rgba(148, 163, 184, 0.24);
              transform: translateX(-50%);
            }
          }
        }


        .mini-chart-wrapper {
          margin-top: 8px;
          width: 100%;
          min-height: 180px;
          position: relative;
        }

        .mini-chart-container {
          height: 180px;
          width: 100%;
        }

        .mini-chart-empty {
          position: absolute;
          inset: 0;
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 12px;
          color: $text-color-secondary;
          pointer-events: none;
        }

        .tag-donut-mini {
          display: flex;
          flex-direction: column;
          align-items: stretch;
          gap: 12px;
          width: 100%;
        }

        .tag-donut-visual {
          width: min(172px, 100%);
          aspect-ratio: 1;
          margin: 0 auto;
        }

        .tag-donut-svg {
          display: block;
          width: 100%;
          height: 100%;
          overflow: visible;
        }

        .tag-donut-track,
        .tag-donut-segment {
          fill: none;
          stroke-width: 24;
        }

        .tag-donut-track {
          stroke: #eef3f8;
        }

        .tag-donut-segment {
          transition:
            stroke-width 0.2s ease,
            opacity 0.2s ease,
            stroke-dasharray 0.35s ease,
            stroke-dashoffset 0.35s ease;

          &:hover {
            opacity: 0.88;
            stroke-width: 27;
          }
        }

        .tag-donut-center-value {
          font-size: 20px;
          font-weight: 700;
          fill: $text-color;
        }

        .tag-donut-center-label {
          font-size: 10px;
          fill: $text-color-secondary;
        }

        .tag-donut-legend {
          display: flex;
          flex-direction: column;
          gap: 8px;
          width: 100%;
        }

        .tag-donut-legend-item {
          display: grid;
          grid-template-columns: 8px minmax(0, 1fr) auto;
          align-items: center;
          gap: 8px;
          min-height: 20px;
          font-size: 12px;
        }

        .tag-donut-dot {
          width: 8px;
          height: 8px;
          border-radius: 2px;
          flex-shrink: 0;
        }

        .tag-donut-name {
          min-width: 0;
          color: $text-color;
          @include text-ellipsis;
        }

        .tag-donut-percent {
          color: $text-color-secondary;
          font-size: 12px;
          white-space: nowrap;
        }
      }
    }
  }

  .main-content-panel {
    flex: 1;
    min-width: 0;
    
    .table-container-card {
      height: 100%;
      
        .table-header-toolbar {
        position: relative;
        width: 100%;
        padding: 16px;
        border-bottom: 1px solid $border-color;
        background: $surface-bg;
        display: flex;
        flex-direction: column;
        gap: 14px;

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
          gap: 8px;
          flex-wrap: wrap;
          align-items: center;

          .collapse-toggle {
            color: $text-color-secondary;
            padding-inline: 10px;
          }

          .toolbar-icon-btn {
            width: 34px;
            min-width: 34px;
            padding-inline: 0;

            :deep(.anticon) {
              transition: transform 0.2s ease;
            }
          }

          .toolbar-icon-btn:hover {
            :deep(.anticon) {
              transform: rotate(40deg);
            }
          }

          .toolbar-icon-btn--animating {
            :deep(.anticon) {
              animation: toolbar-refresh-spin 0.72s linear;
            }
          }
        }

        :deep(.ant-btn-default) {
          background: transparent;
          border-color: rgba($primary-color, 0.38);
          box-shadow: none;
        }

        :deep(.ant-btn-default:hover),
        :deep(.ant-btn-default:focus) {
          background: transparent;
          border-color: rgba($primary-color, 0.55);
          box-shadow: none;
        }

        .search-panel {
          width: 100%;
          overflow: visible;
        }

        .search-form {
          width: 100%;
          padding: 12px;
          border: 1px solid rgba($primary-color, 0.38);
          background: transparent;
          overflow: visible;

          :deep(.ant-input),
          :deep(.ant-input-affix-wrapper),
          :deep(.ant-select-selector),
          :deep(.ant-picker),
          :deep(.ant-btn-default) {
            background: transparent;
            border-color: rgba($primary-color, 0.38);
            box-shadow: none;
          }

          :deep(.ant-input-affix-wrapper .ant-input) {
            background: transparent;
          }

          :deep(.ant-input:hover),
          :deep(.ant-input:focus),
          :deep(.ant-input-affix-wrapper:hover),
          :deep(.ant-input-affix-wrapper-focused),
          :deep(.ant-select:hover .ant-select-selector),
          :deep(.ant-select-focused .ant-select-selector),
          :deep(.ant-picker:hover),
          :deep(.ant-picker-focused),
          :deep(.ant-btn-default:hover),
          :deep(.ant-btn-default:focus) {
            background: transparent;
            border-color: rgba($primary-color, 0.55);
            box-shadow: none;
          }

          :deep(.ant-form-item) {
            margin-bottom: 0;
          }

          :deep(.ant-form-item-label > label) {
            height: 22px;
            font-size: 12px;
            color: $text-color-secondary;
          }

          .search-grid {
            display: grid;
            grid-template-columns: repeat(12, minmax(0, 1fr));
            gap: 10px 12px;
          }

          .search-item {
            min-width: 0;
          }

          .search-item.keyword { grid-column: span 3; }
          .search-item.content { grid-column: span 3; }
          .search-item.tags { grid-column: span 2; }
          .search-item.source { grid-column: span 2; }
          .search-item.severity { grid-column: span 2; }
          .search-item.time { grid-column: span 4; }

          .date-range-inline {
            width: 100%;
          }

          .search-footer {
            margin-top: 12px;
            padding-top: 12px;
            border-top: 1px dashed $border-color;
            display: flex;
            justify-content: flex-end;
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

      @media (max-width: 1400px) {
        .table-header-toolbar {
          .search-form {
            .search-grid {
              grid-template-columns: repeat(8, minmax(0, 1fr));
            }

            .search-item.keyword { grid-column: span 4; }
            .search-item.content { grid-column: span 4; }
            .search-item.tags { grid-column: span 4; }
            .search-item.source { grid-column: span 4; }
            .search-item.severity { grid-column: span 4; }
            .search-item.time { grid-column: span 4; }
          }
        }
      }

      @media (max-width: 992px) {
        .table-header-toolbar {
          padding: 12px;

          .toolbar-title {
            min-width: 0;
            width: 100%;
          }

          .toolbar-right {
            width: 100%;
          }

          .search-form {
            .search-grid {
              grid-template-columns: repeat(2, minmax(0, 1fr));
            }

            .search-item {
              grid-column: span 1 !important;
            }

            .search-item.time {
              grid-column: span 2 !important;
            }
          }
        }
      }

      @media (max-width: 640px) {
        .table-header-toolbar {
          .search-form {
            padding: 10px;

            .search-grid {
              grid-template-columns: minmax(0, 1fr);
            }

            .search-item,
            .search-item.time {
              grid-column: span 1 !important;
            }

            .search-footer {
              justify-content: stretch;
              :deep(.ant-space) {
                width: 100%;
                justify-content: space-between;
              }
            }
          }
        }
      }
    }

    .cyber-table-scroll {
      :deep(.ant-table.ant-table-middle) {
        font-size: 14px;
      }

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

      :deep(.ant-table-row.ant-table-row-level-0) {
        line-height: 2.5;
      }

      .author-cell {
        display: block;
        color: $text-color-secondary;
        @include text-ellipsis;
      }
      
      .poc-identity {
        min-width: 0;

        .primary-name {
          max-width: 100%;
          font-weight: 500;
          color: #393b3d;
          cursor: pointer;
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;

          &:hover {
            text-decoration: underline;
            color: #393b3d;
          }
        }
      }

      .tags-cell {
        display: flex;
        flex-wrap: nowrap;
        align-items: center;
        gap: 6px;
        max-width: 100%;
        overflow: hidden;
        white-space: nowrap;
        .tags-empty { color: $text-color-secondary; font-size: 12px; }

        .table-filter-tag {
          flex: 0 1 auto;
          min-width: 0;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
          cursor: pointer;
          user-select: none;
          transition: opacity 0.2s ease;

          &:hover {
            opacity: 0.78;
          }
        }

        :deep(.ant-tag) {
          margin-inline-end: 0;
          margin-bottom: 0;
          max-width: 100%;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
      }

      .severity-badge {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        padding: 2px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
        
        &.critical {
          color: $critical-color;
          background: #fef2f2;
        }

        &.high {
          color: $high-color;
          background: #fff7ed;
        }

        &.medium {
          color: #b45309;
          background: #fffbeb;
        }

        &.low {
          color: $low-color;
          background: #f0fdf4;
        }

        &.info,
        &.unknown {
          color: $text-color-secondary;
          background: $surface-bg-soft;
        }
      }

    }
  }
}

.poc-detail-modal {
  display: flex;
  flex-direction: column;
  gap: 20px;

  .detail-header {
    display: flex;
    flex-direction: column;
    gap: 12px;

    .detail-title-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 12px;
    }

    .detail-title {
      font-size: 20px;
      font-weight: 600;
      color: $text-color;
    }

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

    .detail-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      align-items: center;

      :deep(.ant-tag) {
        margin-inline-end: 0;
        margin-bottom: 0;
      }
    }
  }

  .detail-grid {
    display: grid;
    grid-template-columns: 300px 1fr;
    gap: 20px;
  }

  .detail-left {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .detail-right {
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .detail-section-title {
    font-size: 13px;
    font-weight: 600;
    color: $text-color;
    margin-bottom: 8px;
  }

  .detail-desc {
    p {
      margin: 0 0 12px;
      color: $text-color;
      line-height: 1.6;
    }
  }

  .inline-edit-descriptions {
    :deep(.ant-descriptions-item-content) {
      vertical-align: middle;
    }
  }

  .detail-references {
    ul {
      margin: 0;
      padding-left: 18px;
    }
    li {
      margin-bottom: 4px;
      a {
        color: $primary-color;
        word-break: break-all;
      }
    }

    .detail-empty-reference {
      margin: 0;
      color: $text-color-secondary;
      font-size: 13px;
      line-height: 1.5;
    }
  }

  .detail-code-editor {
    height: 520px;
    max-height: 78vh;
    border-radius: 0;
    border: 1px solid #1e293b;
    overflow: hidden;

    :deep(.cm-editor) {
      height: 100%;
    }

    :deep(.cm-scroller) {
      font-family: 'Consolas', monospace;
      font-size: 12px;
    }
  }
  .detail-empty {
    text-align: center;
    color: $text-color-secondary;
    padding: 24px 0;
  }
}

.poc-generator-modal {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 0.9fr);
  gap: 16px;
  min-height: 620px;

  .generator-pane {
    border: 0;
    border-radius: 0;
    background: transparent;
    min-height: 0;
  }

  .generator-pane--left {
    padding: 14px 14px 12px;
    overflow: auto;
  }

  .generator-pane--right {
    padding: 12px;
    display: flex;
    flex-direction: column;
  }

  .generator-section-title {
    font-size: 17px;
    font-weight: 700;
    color: $primary-color;
    margin-bottom: 10px;
  }

  .generator-section-title--steps {
    margin-top: 6px;
    margin-bottom: 6px;
  }

  .generator-form {
    :deep(.ant-form-item) {
      margin-bottom: 8px;
    }
  }

  .generator-category-cascader {
    width: 100%;
    position: relative;

    :deep(.ant-select-selector) {
      border-radius: 6px !important;
    }
  }

  .generator-inline-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;

    :deep(.ant-form-item) {
      margin-bottom: 8px;
    }
  }

  .generator-step-tip {
    font-size: 12px;
    color: $text-color-secondary;
    margin-bottom: 8px;

    code {
      padding: 0 4px;
      border-radius: 3px;
      background: rgba($primary-color, 0.1);
      color: $primary-color;
      font-family: 'Monaco', 'Menlo', monospace;
    }
  }

  .generator-step-actions {
    display: flex;
    justify-content: flex-end;
    margin-bottom: 8px;
  }

  .generator-step-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .generator-step-card {
    border: 1px solid rgba(148, 163, 184, 0.26);
    border-radius: 6px;
    background: #ffffff;
    padding: 10px 10px 8px;

    :deep(.ant-form-item) {
      margin-bottom: 8px;
    }

    :deep(.ant-input) {
      font-family: 'Monaco', 'Menlo', monospace;
      font-size: 12px;
    }
  }

  .generator-step-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 4px;
    font-size: 13px;
    font-weight: 600;
    color: $text-color;
  }

  .generator-preview-editor {
    flex: 1;
    min-height: 560px;
    border-radius: 0;
    overflow: hidden;

    :deep(.cm-editor) {
      height: 100%;
      border: 0;
      border-radius: 0;
    }
  }

  .generator-preview-footer {
    margin-top: 8px;
    font-size: 12px;
    color: $text-color-secondary;
  }
}

:deep(.create-category-cascader-popup) {
  left: 0 !important;
  top: 100% !important;
  min-width: 100% !important;
  border: 1px solid rgba(148, 163, 184, 0.3);
  border-radius: 6px;
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.14);
  overflow: hidden;
}

:deep(.create-category-cascader-popup .ant-cascader-menu) {
  min-width: 200px;
}

:deep(.search-filter-dropdown) {
  left: 0 !important;
  top: 100% !important;
}

:deep(.generator-select-dropdown) {
  left: 0 !important;
  top: 100% !important;
}

@media (max-width: 1200px) {
  .poc-generator-modal {
    grid-template-columns: minmax(0, 1fr);
    min-height: auto;

    .generator-inline-grid {
      grid-template-columns: minmax(0, 1fr);
    }

    .generator-preview-editor {
      min-height: 360px;
    }
  }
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

.search-panel-enter-active,
.search-panel-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
  transform-origin: top;
}

.search-panel-enter-from,
.search-panel-leave-to {
  opacity: 0;
  transform: translateY(-4px);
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

@keyframes toolbar-refresh-spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
