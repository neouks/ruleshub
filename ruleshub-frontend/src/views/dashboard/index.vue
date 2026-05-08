<template>
  <PageContainer custom-class="dashboard-page">
    <template #header>
      <div class="page-title-wrap">
        <h2 class="page-title">态势总览</h2>
        <p class="page-subtitle">POC规则、指纹资产与扫描节点运行概览</p>
      </div>
    </template>

    <template #actions>
      <a-radio-group v-model:value="timeRange" size="small" button-style="solid">
        <a-radio-button value="7d">近 7 天</a-radio-button>
        <a-radio-button value="30d">近 30 天</a-radio-button>
      </a-radio-group>
    </template>

    <div class="dashboard-stats-grid">
      <StatMiniCard
        v-for="item in stats"
        :key="item.key"
        :label="item.title"
        :value="item.value"
        :unit="item.unit"
        :trend="item.trend"
        trend-label="较上月"
        class="cyber-stat-card"
        @click="handleStatClick(item)"
      >
        <template #icon>
          <component :is="item.icon" class="stat-icon" :style="{ color: item.color }" />
        </template>
      </StatMiniCard>
    </div>

    <div class="dashboard-middle-row">
      <CyberCard title="POC 严重程度分布" class="trend-card">
        <div class="chart-box" :class="{ 'is-empty': severityChartEmpty }">
          <div v-if="severityChartEmpty" class="chart-empty">暂无数据</div>
          <div v-else class="severity-donut">
            <div class="severity-donut__visual" aria-label="POC严重程度分布图">
              <svg class="severity-donut__svg" viewBox="0 0 240 240" role="img">
                <circle class="donut-track" cx="120" cy="120" :r="DONUT_RADIUS" />
                <circle
                  v-for="segment in severityDonutSegments"
                  :key="segment.severity"
                  class="donut-segment"
                  cx="120"
                  cy="120"
                  :r="DONUT_RADIUS"
                  :stroke="segment.color"
                  :stroke-dasharray="segment.dashArray"
                  :stroke-dashoffset="segment.dashOffset"
                  transform="rotate(-90 120 120)"
                >
                  <title>{{ segment.type }} {{ segment.value }} 条 {{ segment.percentage }}</title>
                </circle>
                <text class="donut-center-value" x="120" y="113" text-anchor="middle">{{ severityDonutTotal }}</text>
                <text class="donut-center-label" x="120" y="139" text-anchor="middle">条 POC</text>
              </svg>
            </div>
            <div class="severity-legend">
              <div v-for="item in severityDonutSegments" :key="item.severity" class="severity-legend-item">
                <span class="legend-dot" :style="{ backgroundColor: item.color }" />
                <span class="legend-name">{{ item.type }}</span>
                <span class="legend-value">
                  <span class="legend-count">{{ item.value }}</span>
                  <span class="legend-percent">{{ item.percentage }}</span>
                </span>
              </div>
            </div>
          </div>
        </div>
      </CyberCard>

      <CyberCard title="最新 POC" class="alert-card" :body-style="{ padding: 0 }">
        <template #extra>
          <a class="header-link" @click.prevent="handleOpenPocList">更多 <right-outlined /></a>
        </template>
        <div class="alert-feed">
          <div v-for="item in recentPocs" :key="item.id" class="alert-item">
            <div class="item-content">
              <div class="item-title">{{ item.name }}</div>
              <div class="item-meta">
                <span class="time">{{ item.date }}</span>
                <span class="type">{{ item.type }}</span>
              </div>
            </div>
            <div class="item-tag">
              <a-tag :color="getSeverityColor(item.severity)">{{ getSeverityText(item.severity) }}</a-tag>
            </div>
          </div>
          <div v-if="!recentPocs.length" class="alert-empty">暂无数据</div>
        </div>
      </CyberCard>
    </div>

  </PageContainer>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onBeforeUnmount, type Component } from 'vue';
import { useRouter } from 'vue-router';
import {
  RightOutlined,
  SecurityScanOutlined,
  FileSearchOutlined,
  ScanOutlined,
  DashboardOutlined,
  RadarChartOutlined,
} from '@ant-design/icons-vue';
import PageContainer from '@/components/PageContainer.vue';
import CyberCard from '@/components/CyberCard.vue';
import StatMiniCard from '@/components/StatMiniCard.vue';
import { getDashboardStats } from '@/api/dashboard';
import { listPocs } from '@/api/poc';
import { formatDateTime } from '@/utils/date';
import { isRecord, toRecord } from '@/utils/object';
import type { PocSeverityStat, POC } from '@/types/api';

const timeRange = ref('7d');
const router = useRouter();

type DashboardRouteName = 'POC' | 'Fingerprint' | 'Dictionary';

interface DashboardStatItem {
  key: string;
  title: string;
  value: number;
  targetValue: number;
  trend: number;
  unit: string;
  icon: Component;
  color: string;
  routeName: DashboardRouteName;
}

interface RecentPocItem {
  id: string;
  name: string;
  severity: string;
  date: string;
  type: string;
}

const stats = ref<DashboardStatItem[]>([
  { key: 'poc_total', title: 'POC 总数', value: 0, targetValue: 0, trend: 12, unit: '条', icon: SecurityScanOutlined, color: '#1677ff', routeName: 'POC' },
  { key: 'poc_new', title: '近7天新增POC', value: 0, targetValue: 0, trend: 5, unit: '条', icon: FileSearchOutlined, color: '#fa8c16', routeName: 'POC' },
  { key: 'fp_total', title: '产品指纹库', value: 0, targetValue: 0, trend: -2, unit: '条', icon: ScanOutlined, color: '#52c41a', routeName: 'Fingerprint' },
  { key: 'fp_new', title: '近7天新增指纹', value: 0, targetValue: 0, trend: 20, unit: '条', icon: DashboardOutlined, color: '#ff4d4f', routeName: 'Fingerprint' },
  { key: 'dict_total', title: '字典总数', value: 0, targetValue: 0, trend: 8, unit: '个', icon: RadarChartOutlined, color: '#13c2c2', routeName: 'Dictionary' },
]);

let statsAnimationFrame = 0;
const severityChartEmpty = ref(true);
const DONUT_RADIUS = 78;
const DONUT_CIRCUMFERENCE = 2 * Math.PI * DONUT_RADIUS;

interface DonutDatum {
  severity: string;
  type: string;
  value: number;
  color: string;
}

interface DonutSegment extends DonutDatum {
  dashArray: string;
  dashOffset: string;
  percentage: string;
}

const severityOrder = ['critical', 'high', 'medium', 'low', 'info', 'unknown'];
const severityColorMap: Record<string, string> = {
  critical: '#ff4d4f',
  high: '#fa8c16',
  medium: '#1677ff',
  low: '#52c41a',
  info: '#94a3b8',
  unknown: '#cbd5e1',
};
const severityDonutData = ref<DonutDatum[]>([]);
const severityDonutTotal = computed(() => severityDonutData.value.reduce((sum, item) => sum + item.value, 0));

const stopStatsAnimation = () => {
  if (!statsAnimationFrame) return;
  cancelAnimationFrame(statsAnimationFrame);
  statsAnimationFrame = 0;
};

const animateStatsToTarget = () => {
  stopStatsAnimation();
  const startTime = performance.now();
  const duration = 900;
  const startValues = stats.value.map((item) => Number(item.value || 0));
  const targetValues = stats.value.map((item) => Number(item.targetValue || 0));

  const tick = (now: number) => {
    const progress = Math.min((now - startTime) / duration, 1);
    const easedProgress = 1 - Math.pow(1 - progress, 3);
    stats.value = stats.value.map((item, index) => ({
      ...item,
      value: Math.round(startValues[index] + (targetValues[index] - startValues[index]) * easedProgress),
    }));
    if (progress < 1) {
      statsAnimationFrame = requestAnimationFrame(tick);
      return;
    }
    statsAnimationFrame = 0;
  };

  statsAnimationFrame = requestAnimationFrame(tick);
};

const handleStatClick = (item: DashboardStatItem) => {
  if (!item?.routeName) return;
  router.push({ name: item.routeName });
};

const handleOpenPocList = () => {
  router.push({ name: 'POC' });
};

const unwrapApiPayload = (value: unknown): Record<string, unknown> => {
  const root = toRecord(value);
  return isRecord(root.data) ? root.data : root;
};

const normalizeSeverity = (severity?: string) => {
  const normalized = (severity || 'unknown').toLowerCase();
  if (['critical', 'high', 'medium', 'low', 'info', 'unknown'].includes(normalized)) {
    return normalized;
  }
  return 'unknown';
};

const normalizeSeverityStats = (statsData: unknown): PocSeverityStat[] => {
  const summary: Record<string, number> = {
    critical: 0,
    high: 0,
    medium: 0,
    low: 0,
    info: 0,
    unknown: 0,
  };
  const addItem = (severity: unknown, count: unknown) => {
    const nextCount = Number(count || 0);
    if (!Number.isFinite(nextCount) || nextCount <= 0) return;
    const key = normalizeSeverity(typeof severity === 'string' ? severity : 'unknown');
    summary[key] += nextCount;
  };

  if (Array.isArray(statsData)) {
    statsData.forEach((item: unknown) => {
      if (!isRecord(item)) return;
      addItem(item.severity, item.count);
    });
  } else if (statsData && typeof statsData === 'object') {
    Object.entries(statsData as Record<string, unknown>).forEach(([severity, count]) => addItem(severity, count));
  }

  return Object.entries(summary)
    .filter(([, count]) => count > 0)
    .map(([severity, count]) => ({ severity, count }));
};

const mapRecentPocItem = (item: POC): RecentPocItem => ({
  id: item.id || item.template_id || item.info?.name || '-',
  name: item.info?.name || item.template_id || '未命名POC',
  severity: normalizeSeverity(item.info?.severity),
  date: formatDateTime(item.updated_at || item.created_at, false),
  type: item.template_id || '-',
});

const fetchRecentPocs = async () => {
  try {
    const res = await listPocs({
      page: 1,
      page_size: 4,
      sort_field: 'updated_at',
      sort_order: 'descend',
    });
    const payload = unwrapApiPayload(res);
    const source = Array.isArray(payload.items) ? payload.items : [];
    recentPocs.value = source.slice(0, 4).map((item) => mapRecentPocItem(item as POC));
  } catch (error) {
    console.error('Failed to fetch recent pocs', error);
    recentPocs.value = [];
  }
};

const fetchStats = async () => {
  try {
    const res = await getDashboardStats();
    const payload = unwrapApiPayload(res);
    const nextTargets = [
      Number(payload.poc_count || 0),
      Number(payload.new_pocs_last_7_days || 0),
      Number(payload.fingerprint_count || 0),
      Number(payload.new_fingerprints_last_7_days || 0),
      Number(payload.dictionary_count || 0),
    ];
    stats.value = stats.value.map((item, index) => ({
      ...item,
      targetValue: nextTargets[index] || 0,
    }));
    animateStatsToTarget();
    const severityStats = normalizeSeverityStats(payload.poc_severity_stats);
    renderDonutChart(severityStats);
  } catch (error) {
    console.error('Failed to fetch dashboard stats', error);
  }
};

const recentPocs = ref<RecentPocItem[]>([]);

const getSeverityText = (sev: string) => {
  const map: Record<string, string> = { critical: '严重', high: '高危', medium: '中危', low: '低危', info: '信息', unknown: '未知' };
  return map[sev] || sev;
};

const getSeverityColor = (sev: string) => {
  const map: Record<string, string> = { critical: 'red', high: 'orange', medium: 'blue', low: 'green', info: 'default', unknown: 'default' };
  return map[sev] || 'default';
};

const buildDonutData = (stats: PocSeverityStat[]): DonutDatum[] => {
  return stats
    .filter((item) => Number(item.count) > 0)
    .map((item) => ({
      severity: normalizeSeverity(item.severity),
      type: getSeverityText(normalizeSeverity(item.severity)),
      value: Number(item.count),
      color: severityColorMap[normalizeSeverity(item.severity)] || severityColorMap.unknown,
    }))
    .sort((a, b) => severityOrder.indexOf(a.severity) - severityOrder.indexOf(b.severity));
};

const formatChartNumber = (value: number) => Number(value.toFixed(3)).toString();

const formatSeverityPercent = (value: number) => {
  const total = severityDonutTotal.value;
  if (!total) return '0%';
  const percent = (value / total) * 100;
  if (percent > 0 && percent < 1) return '<1%';
  return `${Math.round(percent)}%`;
};

const renderDonutChart = (severityStats: PocSeverityStat[]) => {
  const data = buildDonutData(severityStats);
  severityDonutData.value = data;
  severityChartEmpty.value = data.length === 0;
};

const severityDonutSegments = computed<DonutSegment[]>(() => {
  const total = severityDonutTotal.value;
  if (!total) return [];
  let offset = 0;
  const gap = severityDonutData.value.length > 1 ? 2 : 0;
  return severityDonutData.value.map((item) => {
    const rawDash = (item.value / total) * DONUT_CIRCUMFERENCE;
    const visibleDash = Math.max(rawDash - gap, Math.min(rawDash, 1.5));
    const segment = {
      ...item,
      dashArray: `${formatChartNumber(visibleDash)} ${formatChartNumber(Math.max(DONUT_CIRCUMFERENCE - visibleDash, 0))}`,
      dashOffset: formatChartNumber(-offset),
      percentage: formatSeverityPercent(item.value),
    };
    offset += rawDash;
    return segment;
  });
});

onMounted(() => {
  fetchStats();
  fetchRecentPocs();
});

onBeforeUnmount(() => {
  stopStatsAnimation();
});
</script>

<style lang="scss" scoped>
.dashboard-page {
  .page-title-wrap {
    display: flex;
    flex-direction: column;
    gap: 2px;

    .page-title {
      margin: 0;
      font-size: 22px;
      font-weight: 700;
      color: $text-color;
    }

    .page-subtitle {
      margin: 0;
      font-size: 13px;
      color: $text-color-secondary;
    }
  }
}

.dashboard-stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 16px;
  margin-bottom: 22px;

  .cyber-stat-card {
    cursor: pointer;
  }
}

.dashboard-middle-row {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(300px, 1fr);
  gap: 20px;
  margin-bottom: 22px;

  .trend-card {
    .chart-box {
      position: relative;
      min-height: 320px;
      height: 320px;

      &.is-empty {
        display: flex;
        align-items: center;
        justify-content: center;
      }

      .chart-empty {
        color: $text-color-secondary;
        font-size: 13px;
      }

      .severity-donut {
        display: grid;
        grid-template-columns: minmax(220px, 320px) minmax(160px, 220px);
        align-items: center;
        justify-content: center;
        gap: 30px;
        height: 100%;
        min-height: 320px;
        padding: 8px 24px;
      }

      .severity-donut__visual {
        width: min(320px, 100%);
        aspect-ratio: 1;
      }

      .severity-donut__svg {
        display: block;
        width: 100%;
        height: 100%;
        overflow: visible;
      }

      .donut-track,
      .donut-segment {
        fill: none;
        stroke-width: 34;
      }

      .donut-track {
        stroke: #eef3f8;
      }

      .donut-segment {
        transition:
          stroke-width 0.2s ease,
          opacity 0.2s ease,
          stroke-dasharray 0.35s ease,
          stroke-dashoffset 0.35s ease;

        &:hover {
          opacity: 0.88;
          stroke-width: 38;
        }
      }

      .donut-center-value {
        font-size: 28px;
        font-weight: 700;
        fill: $text-color;
      }

      .donut-center-label {
        font-size: 12px;
        fill: $text-color-secondary;
      }

      .severity-legend {
        display: flex;
        flex-direction: column;
        gap: 12px;
        width: 100%;
      }

      .severity-legend-item {
        display: grid;
        grid-template-columns: 10px minmax(0, 1fr) auto;
        align-items: center;
        gap: 10px;
        min-height: 24px;
        font-size: 13px;
      }

      .legend-dot {
        width: 10px;
        height: 10px;
        border-radius: 2px;
      }

      .legend-name {
        min-width: 0;
        color: $text-color;
        @include text-ellipsis;
      }

      .legend-value {
        display: inline-flex;
        align-items: baseline;
        gap: 6px;
        justify-content: flex-end;
        color: $text-color-secondary;
        white-space: nowrap;
      }

      .legend-count {
        font-weight: 700;
        color: $text-color;
      }

      .legend-percent {
        font-size: 12px;
      }
    }
  }

  .alert-card {
    .alert-feed {
      .alert-item {
        display: flex;
        align-items: center;
        gap: 12px;
        padding: 14px 16px;
        border-bottom: 1px solid #ecf2fb;
        transition: background-color 0.2s ease;

        &:hover {
          background: #f8fbff;
        }

        &:last-child {
          border-bottom: none;
        }

        .item-content {
          flex: 1;
          min-width: 0;

          .item-title {
            font-size: 14px;
            font-weight: 500;
            color: $text-color;
            margin-bottom: 4px;
            @include text-ellipsis;
          }

          .item-meta {
            display: flex;
            gap: 10px;
            flex-wrap: wrap;
            font-size: 12px;
            color: $text-color-secondary;
          }
        }
      }

      .alert-empty {
        padding: 20px 16px;
        text-align: center;
        font-size: 13px;
        color: $text-color-secondary;
      }
    }
  }
}

.header-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: $primary-color;
  cursor: pointer;
}

@media (max-width: 1280px) {
  .dashboard-middle-row {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .dashboard-page {
    .page-title-wrap {
      .page-title {
        font-size: 19px;
      }
    }
  }

  .dashboard-stats-grid {
    grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
    gap: 12px;
  }

  .dashboard-middle-row {
    .trend-card {
      .chart-box {
        height: auto;
        min-height: 300px;
      }

      .severity-donut {
        grid-template-columns: 1fr;
        gap: 14px;
        min-height: 300px;
        padding: 10px 12px 16px;
      }

      .severity-donut__visual {
        width: min(240px, 100%);
        margin: 0 auto;
      }

      .severity-legend {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(128px, 1fr));
        gap: 10px 14px;
      }
    }

    .alert-card {
      .alert-feed {
        .alert-item {
          padding: 12px;
        }
      }
    }
  }
}
</style>
