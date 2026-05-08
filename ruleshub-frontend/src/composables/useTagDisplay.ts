export const useTagDisplay = (limit: number) => {
  const getVisibleTags = (tags?: string[]) => (tags || []).slice(0, limit);

  const getHiddenTagCount = (tags?: string[]) => Math.max(0, (tags?.length || 0) - limit);

  const getTagTooltip = (tags?: string[]) => (tags || []).join(', ');

  return {
    getVisibleTags,
    getHiddenTagCount,
    getTagTooltip,
  };
};
