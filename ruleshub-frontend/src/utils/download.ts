type HeaderMap = Record<string, unknown> | undefined;

const decodeFilename = (raw: string) => {
  try {
    return decodeURIComponent(raw);
  } catch {
    return raw;
  }
};

const getContentDisposition = (headers: HeaderMap) => {
  if (!headers) return '';
  const value = headers['content-disposition'] ?? headers['Content-Disposition'];
  return typeof value === 'string' ? value : '';
};

export const resolveDownloadFilename = (
  headers: HeaderMap,
  fallback: string,
  normalize?: (filename: string) => string,
) => {
  const normalizeName = normalize ?? ((value: string) => value);
  const disposition = getContentDisposition(headers);
  if (!disposition) return normalizeName(fallback);

  const utf8Match = disposition.match(/filename\*=UTF-8''([^;]+)/i);
  if (utf8Match?.[1]) {
    return normalizeName(decodeFilename(utf8Match[1].replace(/"/g, '')));
  }

  const normalMatch = disposition.match(/filename="?([^";]+)"?/i);
  if (normalMatch?.[1]) {
    return normalizeName(decodeFilename(normalMatch[1]));
  }

  return normalizeName(fallback);
};

export const downloadBlob = (blob: Blob, filename: string) => {
  const objectUrl = window.URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = objectUrl;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  window.URL.revokeObjectURL(objectUrl);
};
