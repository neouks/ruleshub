export const isRecord = (value: unknown): value is Record<string, unknown> => (
  !!value && typeof value === 'object' && !Array.isArray(value)
);

export const toRecord = (value: unknown): Record<string, unknown> => (
  isRecord(value) ? value : {}
);
