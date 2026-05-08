import { computed, reactive, ref, watch } from 'vue';
import YAML from 'yaml';

export interface CreatePocStep {
  key: string;
  rawRequest: string;
}

interface CreatePocGeneratorForm {
  name: string;
  severity: string;
  fofaQuery: string;
  description: string;
  tagsText: string;
  author: string;
  inputVariables: string;
}

const DEFAULT_AUTHOR = 'RULESHUB';
const DEFAULT_SEVERITY = 'high';
const DEFAULT_RAW_REQUEST = 'GET / HTTP/1.1\nHost: {{Hostname}}\nUser-Agent: Mozilla/5.0';

const parseMultiInputTokens = (value: string) => {
  return value
    .split(/[\n,，]/)
    .map((item) => item.trim())
    .filter((item) => item.length > 0);
};

const parseTagsText = (value: string) => {
  return Array.from(new Set(parseMultiInputTokens(value)));
};

const toRecord = (value: unknown): Record<string, unknown> => (
  value && typeof value === 'object' && !Array.isArray(value)
    ? value as Record<string, unknown>
    : {}
);

const normalizeVariableName = (value: string) => {
  return value
    .trim()
    .replace(/[^a-zA-Z0-9_]/g, '_')
    .replace(/^[^a-zA-Z_]+/, '')
    .replace(/_+/g, '_');
};

const parseVariableNames = (value: string) => {
  return Array.from(new Set(
    parseMultiInputTokens(value)
      .map((item) => normalizeVariableName(item))
      .filter((item) => item.length > 0),
  ));
};

const toTemplateId = (name: string) => {
  const normalized = name
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
  return normalized || 'custom-poc';
};

const quoteYamlValue = (value: string) => JSON.stringify(value);
const toYamlPlainValue = (value: string) => value.trim().replace(/\r?\n+/g, ' ');

const indentBlock = (value: string, spaces: number) => {
  const prefix = ' '.repeat(spaces);
  return value
    .split('\n')
    .map((line) => `${prefix}${line}`)
    .join('\n');
};

const buildStepRawRequest = (step: CreatePocStep) => {
  return step.rawRequest
    .replace(/\r/g, '')
    .split('\n')
    .map((line) => line.replace(/\s+$/g, ''))
    .join('\n')
    .trim();
};

const buildHttpYaml = (steps: CreatePocStep[]) => {
  const lines: string[] = ['  - raw:'];
  steps.forEach((step, index) => {
    const rawRequest = buildStepRawRequest(step);
    if (index > 0) lines.push('');
    lines.push('      - |');
    lines.push(indentBlock(rawRequest, 10));
  });
  lines.push('');
  lines.push('    matchers:');
  lines.push('      - type: dsl');
  lines.push('        dsl:');
  lines.push('          - "status_code == 200"');
  return lines.join('\n');
};

const createDefaultStep = (seed: number): CreatePocStep => ({
  key: `step_${Date.now()}_${seed}`,
  rawRequest: DEFAULT_RAW_REQUEST,
});

const parseYamlTextArray = (value: unknown) => {
  if (typeof value === 'string') {
    const normalized = value.replace(/\r/g, '').trim();
    return normalized ? [normalized] : [];
  }
  if (!Array.isArray(value)) return [];
  return value
    .map((item) => (typeof item === 'string' ? item.replace(/\r/g, '').trim() : ''))
    .filter((item) => item.length > 0);
};

const parseYamlTags = (value: unknown) => {
  if (Array.isArray(value)) {
    return value
      .map((item) => String(item || '').trim())
      .filter((item) => item.length > 0);
  }
  if (typeof value === 'string') {
    return parseTagsText(value);
  }
  return [];
};

const parseYamlVariables = (value: unknown) => {
  const record = toRecord(value);
  const keys = Object.keys(record)
    .map((item) => String(item || '').trim())
    .filter((item) => item.length > 0);
  return Array.from(new Set(keys));
};

const parseYamlRawRequests = (value: unknown) => {
  const entries = Array.isArray(value) ? value : [value];
  const rawRequests: string[] = [];
  entries.forEach((entry) => {
    const block = toRecord(entry);
    const currentRaw = parseYamlTextArray(block.raw);
    if (currentRaw.length) {
      rawRequests.push(...currentRaw);
    }
  });
  return rawRequests;
};

export const usePocGenerator = () => {
  const CREATE_POC_SEVERITY_OPTIONS = ['critical', 'high', 'medium', 'low', 'info'];
  const createPocForm = reactive<CreatePocGeneratorForm>({
    name: '',
    severity: DEFAULT_SEVERITY,
    fofaQuery: '',
    description: '',
    tagsText: '',
    author: DEFAULT_AUTHOR,
    inputVariables: '',
  });

  const createStepKeySeed = ref(0);
  const createPocSteps = ref<CreatePocStep[]>([]);
  const createPocPreviewContent = ref('');
  const syncingFromForm = ref(false);
  const syncingFromPreview = ref(false);

  const createDefaultPocStep = () => {
    createStepKeySeed.value += 1;
    return createDefaultStep(createStepKeySeed.value);
  };

  const createPocStepFromRaw = (rawRequest: string): CreatePocStep => {
    const step = createDefaultPocStep();
    step.rawRequest = rawRequest.replace(/\r/g, '').trim() || DEFAULT_RAW_REQUEST;
    return step;
  };

  const buildCreatePocYaml = () => {
    const name = createPocForm.name.trim() || '未命名漏洞';
    const author = createPocForm.author.trim() || DEFAULT_AUTHOR;
    const severity = createPocForm.severity || DEFAULT_SEVERITY;
    const description = createPocForm.description.trim();
    const fofaQuery = createPocForm.fofaQuery.trim();
    const tags = parseTagsText(createPocForm.tagsText);
    const variableNames = parseVariableNames(createPocForm.inputVariables);
    const steps = createPocSteps.value.length
      ? createPocSteps.value
      : [{
          key: 'fallback',
          rawRequest: 'GET / HTTP/1.1\nHost: {{Hostname}}',
        }];

    const lines: string[] = [
      `id: ${toTemplateId(name)}`,
      '',
      'info:',
      `  name: ${toYamlPlainValue(name)}`,
      `  author: ${toYamlPlainValue(author)}`,
      `  severity: ${severity}`,
    ];

    if (description) {
      lines.push(`  description: ${toYamlPlainValue(description)}`);
    }
    if (tags.length) {
      lines.push(`  tags: ${tags.map((item) => toYamlPlainValue(item)).join(',')}`);
    }
    if (fofaQuery) {
      lines.push('  metadata:');
      lines.push(`    fofa-query: ${quoteYamlValue(fofaQuery)}`);
    }

    if (variableNames.length) {
      lines.push('', 'variables:');
      variableNames.forEach((item) => {
        lines.push(`  ${item}: "{{${item}}}"`);
      });
    }

    lines.push('', 'http:');
    lines.push(buildHttpYaml(steps));

    return lines.join('\n');
  };

  const syncPreviewFromForm = () => {
    const nextPreview = buildCreatePocYaml();
    if (createPocPreviewContent.value === nextPreview) return;
    syncingFromForm.value = true;
    createPocPreviewContent.value = nextPreview;
    syncingFromForm.value = false;
  };

  const syncFormFromPreview = (source: string) => {
    let parsed: unknown;
    try {
      parsed = YAML.parse(source);
    } catch {
      return;
    }
    const doc = toRecord(parsed);
    const hasInfoBlock = Object.prototype.hasOwnProperty.call(doc, 'info');
    const hasHttpBlock = Object.prototype.hasOwnProperty.call(doc, 'http');
    if (!hasInfoBlock && !hasHttpBlock) return;
    const info = toRecord(doc.info);
    const metadata = toRecord(info.metadata ?? doc.metadata);
    const name = String(info.name ?? '').trim();
    const author = String(info.author ?? '').trim();
    const severityRaw = String(info.severity ?? '').trim().toLowerCase();
    const description = String(info.description ?? '').trim();
    const fofaQuery = String(metadata['fofa-query'] ?? '').trim();
    const tags = parseYamlTags(info.tags);
    const variables = parseYamlVariables(doc.variables);
    const rawRequests = parseYamlRawRequests(doc.http);

    syncingFromPreview.value = true;
    try {
      createPocForm.name = name;
      createPocForm.author = author || DEFAULT_AUTHOR;
      createPocForm.severity = CREATE_POC_SEVERITY_OPTIONS.includes(severityRaw)
        ? severityRaw
        : DEFAULT_SEVERITY;
      createPocForm.description = description;
      createPocForm.fofaQuery = fofaQuery;
      createPocForm.tagsText = tags.join(',');
      createPocForm.inputVariables = variables.join(',');
      createPocSteps.value = rawRequests.length
        ? rawRequests.map((item) => createPocStepFromRaw(item))
        : [createDefaultPocStep()];
    } finally {
      syncingFromPreview.value = false;
    }
  };

  watch(
    [
      () => createPocForm.name,
      () => createPocForm.severity,
      () => createPocForm.fofaQuery,
      () => createPocForm.description,
      () => createPocForm.tagsText,
      () => createPocForm.author,
      () => createPocForm.inputVariables,
      () => createPocSteps.value.map((step) => step.rawRequest),
    ],
    () => {
      if (syncingFromPreview.value) return;
      syncPreviewFromForm();
    },
    { immediate: true, flush: 'sync' }
  );

  watch(
    createPocPreviewContent,
    (value) => {
      if (syncingFromForm.value) return;
      syncFormFromPreview(value);
    },
    { flush: 'sync' }
  );

  const createPocVariableNames = computed(() => parseVariableNames(createPocForm.inputVariables));

  const addCreatePocStep = () => {
    createPocSteps.value = [...createPocSteps.value, createDefaultPocStep()];
  };

  const removeCreatePocStep = (stepKey: string) => {
    if (createPocSteps.value.length <= 1) return false;
    createPocSteps.value = createPocSteps.value.filter((item) => item.key !== stepKey);
    return true;
  };

  const resetCreatePocGenerator = () => {
    createPocForm.name = '';
    createPocForm.severity = DEFAULT_SEVERITY;
    createPocForm.fofaQuery = '';
    createPocForm.description = '';
    createPocForm.tagsText = '';
    createPocForm.author = DEFAULT_AUTHOR;
    createPocForm.inputVariables = '';
    createPocSteps.value = [createDefaultPocStep()];
    syncPreviewFromForm();
  };

  return {
    CREATE_POC_SEVERITY_OPTIONS,
    createPocForm,
    createPocSteps,
    createPocPreviewContent,
    createPocVariableNames,
    addCreatePocStep,
    removeCreatePocStep,
    resetCreatePocGenerator,
  };
};
