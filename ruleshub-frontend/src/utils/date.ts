const toDate = (value?: string) => {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
};

const pad = (value: number) => String(value).padStart(2, '0');

export const formatDateTime = (value?: string, _includeSeconds = false) => {
  if (!value) return '-';
  const date = toDate(value);
  if (!date) return value;
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
};

export const formatDateTimeLocale = (value?: string, _locale = 'zh-CN') => formatDateTime(value);
