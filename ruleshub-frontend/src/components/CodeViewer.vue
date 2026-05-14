<template>
  <div
    ref="editorRef"
    class="code-viewer"
    :class="{ 'code-viewer--editable': !readonly, 'code-viewer--readonly': readonly }"
  ></div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onBeforeUnmount, watch } from 'vue';
import { Compartment, EditorState, type Extension } from '@codemirror/state';
import {
  EditorView,
  drawSelection,
  dropCursor,
  highlightActiveLine,
  highlightActiveLineGutter,
  highlightSpecialChars,
  keymap,
  lineNumbers,
  rectangularSelection,
  scrollPastEnd,
} from '@codemirror/view';
import {
  defaultKeymap,
  history,
  historyKeymap,
  indentWithTab,
} from '@codemirror/commands';
import {
  bracketMatching,
  foldGutter,
  foldKeymap,
  HighlightStyle,
  indentOnInput,
  syntaxHighlighting,
} from '@codemirror/language';
import { yaml } from '@codemirror/lang-yaml';
import {
  autocompletion,
  closeBrackets,
  closeBracketsKeymap,
  completionKeymap,
} from '@codemirror/autocomplete';
import {
  highlightSelectionMatches,
  search,
  searchKeymap,
} from '@codemirror/search';
import {
  lintGutter,
  linter,
  lintKeymap,
  type Diagnostic,
} from '@codemirror/lint';
import { tags } from '@lezer/highlight';
import YAML from 'yaml';

const props = withDefaults(
  defineProps<{
    modelValue?: string;
    content?: string;
    readonly?: boolean;
  }>(),
  {
    modelValue: undefined,
    content: '',
    readonly: true,
  }
);

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

const editorRef = ref<HTMLElement | null>(null);
let editorView: EditorView | null = null;

const editableCompartment = new Compartment();
const lintCompartment = new Compartment();
const editorContent = computed(() => (props.modelValue ?? props.content ?? ''));

const themeExtension = EditorView.theme(
  {
    '&': {
      height: '100%',
      color: '#d4d4d4',
      backgroundColor: '#0f172a',
      fontSize: '12px',
    },
    '&.cm-focused': {
      outline: 'none',
    },
    '.cm-scroller': {
      height: '100%',
      overflow: 'auto',
      fontFamily: 'Monaco, Menlo, Consolas, monospace',
      lineHeight: '1.6',
      scrollbarColor: '#334155 #0f172a',
    },
    '.cm-scroller::-webkit-scrollbar': {
      width: '10px',
      height: '10px',
    },
    '.cm-scroller::-webkit-scrollbar-track': {
      backgroundColor: '#0f172a',
    },
    '.cm-scroller::-webkit-scrollbar-thumb': {
      backgroundColor: '#334155',
      border: '2px solid #0f172a',
      borderRadius: '999px',
    },
    '.cm-scroller::-webkit-scrollbar-thumb:hover': {
      backgroundColor: '#475569',
    },
    '.cm-content': {
      minHeight: '100%',
      padding: '12px 0',
      caretColor: '#93c5fd',
    },
    '.cm-line': {
      padding: '0 14px',
    },
    '.cm-gutters': {
      backgroundColor: '#111827',
      color: '#64748b',
      borderRight: '1px solid rgba(148, 163, 184, 0.18)',
      fontFamily: 'Monaco, Menlo, Consolas, monospace',
      fontSize: '12px',
    },
    '.cm-activeLineGutter': {
      backgroundColor: 'rgba(59, 130, 246, 0.12)',
      color: '#bfdbfe',
    },
    '.cm-activeLine': {
      backgroundColor: 'rgba(59, 130, 246, 0.08)',
    },
    '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': {
      backgroundColor: 'rgba(96, 165, 250, 0.28)',
    },
    '.cm-cursor': {
      borderLeftColor: '#93c5fd',
    },
    '.cm-foldPlaceholder': {
      backgroundColor: '#1e293b',
      border: '1px solid rgba(148, 163, 184, 0.25)',
      color: '#cbd5e1',
    },
    '.cm-searchMatch': {
      backgroundColor: 'rgba(250, 204, 21, 0.28)',
      outline: '1px solid rgba(250, 204, 21, 0.38)',
    },
    '.cm-searchMatch-selected': {
      backgroundColor: 'rgba(251, 146, 60, 0.36)',
    },
    '.cm-tooltip': {
      borderRadius: '6px',
      border: '1px solid rgba(148, 163, 184, 0.28)',
      backgroundColor: '#111827',
      color: '#e5e7eb',
    },
    '.cm-tooltip-autocomplete ul li[aria-selected]': {
      backgroundColor: '#2563eb',
      color: '#ffffff',
    },
    '.cm-diagnostic': {
      borderRadius: '4px',
    },
    '&.cm-readonly .cm-content, &.cm-readonly .cm-line': {
      cursor: 'default',
    },
    '&.cm-editable .cm-content, &.cm-editable .cm-line': {
      cursor: 'text',
    },
  },
  { dark: true }
);

const highlightExtension = syntaxHighlighting(
  HighlightStyle.define([
    { tag: tags.keyword, color: '#c084fc' },
    { tag: [tags.name, tags.propertyName], color: '#93c5fd' },
    { tag: [tags.string, tags.special(tags.string)], color: '#86efac' },
    { tag: tags.number, color: '#fbbf24' },
    { tag: tags.bool, color: '#f472b6' },
    { tag: tags.comment, color: '#64748b', fontStyle: 'italic' },
    { tag: tags.punctuation, color: '#cbd5e1' },
    { tag: tags.operator, color: '#f8fafc' },
    { tag: tags.invalid, color: '#fecaca', textDecoration: 'underline wavy #ef4444' },
  ])
);

const getYamlErrorRange = (error: unknown, state: EditorState) => {
  const payload = (error && typeof error === 'object')
    ? (error as { pos?: number | [number, number]; linePos?: Array<{ line: number; col: number }>; message?: string })
    : {};
  const docLength = state.doc.length;

  if (Array.isArray(payload.pos) && payload.pos.length > 0) {
    const from = Math.max(0, Math.min(docLength, payload.pos[0] ?? 0));
    const to = Math.max(from, Math.min(docLength, payload.pos[1] ?? from + 1));
    return { from, to: to === from ? Math.min(docLength, from + 1) : to };
  }

  if (typeof payload.pos === 'number') {
    const from = Math.max(0, Math.min(docLength, payload.pos));
    return { from, to: Math.min(docLength, from + 1) };
  }

  const firstLinePos = payload.linePos?.[0];
  if (firstLinePos && firstLinePos.line > 0) {
    const line = state.doc.line(Math.min(state.doc.lines, firstLinePos.line));
    const from = Math.min(line.to, line.from + Math.max(0, firstLinePos.col - 1));
    return { from, to: Math.min(line.to, from + 1) };
  }

  return { from: 0, to: Math.min(docLength, 1) };
};

const yamlLinter = linter((view): Diagnostic[] => {
  const source = view.state.doc.toString();
  if (!source.trim()) return [];

  try {
    YAML.parse(source);
    return [];
  } catch (error: unknown) {
    const payload = (error && typeof error === 'object') ? (error as { message?: string }) : {};
    const range = getYamlErrorRange(error, view.state);
    return [
      {
        from: range.from,
        to: range.to,
        severity: 'error',
        message: payload.message || 'YAML 语法错误',
      },
    ];
  }
});

const editableExtension = () => [
  EditorView.editable.of(!props.readonly),
  EditorState.readOnly.of(props.readonly),
  EditorView.editorAttributes.of({
    class: props.readonly ? 'cm-readonly' : 'cm-editable',
    'aria-readonly': String(props.readonly),
  }),
];

const lintExtension = () => props.readonly ? [] : [lintGutter(), yamlLinter];

const buildExtensions = (): Extension[] => [
  lineNumbers(),
  highlightActiveLineGutter(),
  highlightSpecialChars(),
  history(),
  foldGutter(),
  drawSelection(),
  dropCursor(),
  EditorState.allowMultipleSelections.of(true),
  indentOnInput(),
  bracketMatching(),
  closeBrackets(),
  rectangularSelection(),
  highlightActiveLine(),
  search({ top: true }),
  highlightSelectionMatches(),
  autocompletion({ activateOnTyping: true }),
  yaml(),
  EditorView.lineWrapping,
  scrollPastEnd(),
  keymap.of([
    indentWithTab,
    ...closeBracketsKeymap,
    ...defaultKeymap,
    ...searchKeymap,
    ...historyKeymap,
    ...foldKeymap,
    ...completionKeymap,
    ...lintKeymap,
  ]),
  EditorView.updateListener.of((update) => {
    if (!update.docChanged || props.readonly) return;
    emit('update:modelValue', update.state.doc.toString());
  }),
  editableCompartment.of(editableExtension()),
  lintCompartment.of(lintExtension()),
  themeExtension,
  highlightExtension,
];

const createEditor = (content: string) => {
  if (!editorRef.value) return;
  editorRef.value.innerHTML = '';
  editorView = new EditorView({
    state: EditorState.create({
      doc: content,
      extensions: buildExtensions(),
    }),
    parent: editorRef.value,
  });
};

const destroyEditor = () => {
  editorView?.destroy();
  editorView = null;
};

const syncContent = (content: string) => {
  if (!editorView) return;
  const current = editorView.state.doc.toString();
  if (current === content) return;
  editorView.dispatch({
    changes: { from: 0, to: editorView.state.doc.length, insert: content },
  });
};

const syncReadonly = () => {
  if (!editorView) return;
  editorView.dispatch({
    effects: [
      editableCompartment.reconfigure(editableExtension()),
      lintCompartment.reconfigure(lintExtension()),
    ],
  });
};

watch(
  editorContent,
  (value) => syncContent(value ?? '')
);

watch(
  () => props.readonly,
  () => syncReadonly()
);

onMounted(() => {
  createEditor(editorContent.value);
});

onBeforeUnmount(() => {
  destroyEditor();
});
</script>

<style scoped>
.code-viewer {
  width: 100%;
  height: 100%;
  min-height: 0;
  overflow: auto;
  cursor: default;
}

.code-viewer :deep(.cm-editor) {
  width: 100%;
  height: 100%;
  min-height: 0;
}

.code-viewer :deep(.cm-scroller) {
  min-height: 0;
}

.code-viewer--editable {
  cursor: text;
}

.code-viewer--readonly {
  cursor: default;
}
</style>
