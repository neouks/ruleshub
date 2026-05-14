<template>
  <a-modal
    v-model:open="visible"
    title="测试 POC"
    width="860px"
    centered
    :confirm-loading="testing"
    ok-text="开始测试"
    cancel-text="关闭"
    wrap-class-name="poc-test-modal"
    @ok="handleRun"
    @cancel="handleCancel"
  >
    <div class="poc-test-panel">
      <a-form layout="vertical">
        <a-form-item label="测试目标" required>
          <a-input
            v-model:value="target"
            allow-clear
            placeholder="请输入 URL 或 IP，例如 https://example.com"
            @pressEnter="handleRun"
          />
        </a-form-item>
      </a-form>

      <div v-if="result" class="poc-test-result">
        <div class="poc-test-status" :class="result.matcher_status ? 'is-vulnerable' : 'is-safe'">
          {{ formatPocTestSummary(result) }}
        </div>
        <div class="poc-test-meta">
          <div>matcher-status：{{ result.matcher_status ?? '-' }}</div>
          <div>matched-at：{{ result.matched_at || '-' }}</div>
          <div>timestamp：{{ result.timestamp || '-' }}</div>
          <div>duration：{{ result.duration || '-' }}</div>
        </div>
        <div class="poc-test-section-title">request</div>
        <pre class="poc-test-code">{{ result.http_request || '-' }}</pre>
        <div class="poc-test-section-title">response</div>
        <pre class="poc-test-code">{{ result.http_response || '-' }}</pre>
        <div class="poc-test-section-title">raw json</div>
        <pre class="poc-test-code">{{ rawJSON || result.console_output || '-' }}</pre>
      </div>
    </div>
  </a-modal>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { message } from 'ant-design-vue';
import { testPoc } from '@/api/poc';
import { getErrorMessage } from '@/utils/error';
import { formatPocTestRawJSON, formatPocTestSummary, getSinglePocTestResult } from '@/utils/pocTestResult';
import type { POC, PocScanResult } from '@/types/api';

const visible = defineModel<boolean>('open', { default: false });

const props = defineProps<{
  poc: POC | null;
}>();

const target = ref('');
const testing = ref(false);
const result = ref<PocScanResult | undefined>();

const rawJSON = computed(() => formatPocTestRawJSON(result.value));

const reset = () => {
  target.value = '';
  result.value = undefined;
};

const handleRun = async () => {
  if (!props.poc?.id) {
    message.warning('暂无可测试的 POC');
    return;
  }
  const normalizedTarget = target.value.trim();
  if (!normalizedTarget) {
    message.warning('请输入测试目标');
    return;
  }

  testing.value = true;
  try {
    const res = await testPoc(props.poc.id, normalizedTarget);
    result.value = getSinglePocTestResult(res, normalizedTarget, props.poc.template_id);
  } catch (error: unknown) {
    console.error('Failed to test POC', error);
    message.error(getErrorMessage(error, '测试失败'));
  } finally {
    testing.value = false;
  }
};

const handleCancel = () => {
  visible.value = false;
};

defineExpose({
  reset,
});
</script>

<style lang="scss" scoped>
.poc-test-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.poc-test-result {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 60vh;
  overflow: auto;
}

.poc-test-status {
  padding: 8px 10px;
  border: 1px solid rgba(148, 163, 184, 0.28);
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  color: #334155;
  background: #f8fafc;
}

.poc-test-status.is-vulnerable {
  color: #b42318;
  border-color: rgba(245, 34, 45, 0.28);
  background: rgba(245, 34, 45, 0.06);
}

.poc-test-status.is-safe {
  color: #166534;
  border-color: rgba(82, 196, 26, 0.3);
  background: rgba(82, 196, 26, 0.08);
}

.poc-test-meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 12px;
  font-size: 12px;
  color: #475569;
}

.poc-test-section-title {
  margin-top: 4px;
  font-size: 12px;
  font-weight: 700;
  color: #1e293b;
}

.poc-test-code {
  max-height: 220px;
  margin: 0;
  padding: 10px;
  overflow: auto;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: #0f172a;
  color: #dbeafe;
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
}

@media (max-width: 640px) {
  .poc-test-meta {
    grid-template-columns: 1fr;
  }
}
</style>
