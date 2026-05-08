export const splitNonEmptyLines = (value: unknown) =>
  String(value ?? '')
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0);

export const splitCommaValues = (value: string) =>
  value
    .replace(/，/g, ',')
    .split(',')
    .map((item) => item.trim())
    .filter((item) => item.length > 0);
