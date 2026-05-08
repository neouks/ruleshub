export const normalizeCategoryPath = (value: unknown) =>
  String(value ?? '')
    .split('/')
    .map((segment) => segment.trim())
    .filter((segment) => segment.length > 0)
    .join('/');

export const buildCategoryValuePath = (path: unknown) => {
  const normalized = normalizeCategoryPath(path);
  if (!normalized) return [];
  const segments = normalized.split('/');
  const values: string[] = [];
  let current = '';
  segments.forEach((segment) => {
    current = current ? `${current}/${segment}` : segment;
    values.push(current);
  });
  return values;
};

export const getCategoryLeafName = (path: unknown) => {
  const normalized = normalizeCategoryPath(path);
  if (!normalized) return '';
  const segments = normalized.split('/');
  return segments[segments.length - 1] || '';
};

export const getCategoryParentPath = (path: unknown) => {
  const normalized = normalizeCategoryPath(path);
  if (!normalized) return '';
  const segments = normalized.split('/');
  segments.pop();
  return segments.join('/');
};

export const pathHasPrefix = (targetPath: unknown, basePath: unknown) => {
  const target = normalizeCategoryPath(targetPath);
  const base = normalizeCategoryPath(basePath);
  if (!target || !base) return false;
  return target === base || target.startsWith(`${base}/`);
};

export const replacePathPrefix = (targetPath: unknown, oldPath: unknown, newPath: unknown) => {
  const target = normalizeCategoryPath(targetPath);
  const oldValue = normalizeCategoryPath(oldPath);
  const nextValue = normalizeCategoryPath(newPath);
  if (!target || !oldValue || !nextValue) return target;
  if (target === oldValue) return nextValue;
  if (target.startsWith(`${oldValue}/`)) {
    return `${nextValue}${target.slice(oldValue.length)}`;
  }
  return target;
};
