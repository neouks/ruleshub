export const createTablePagination = (pageSize = 20) => ({
  current: 1,
  pageSize,
  total: 0,
  showSizeChanger: true,
  showTotal: (total: number) => `共 ${total} 条`,
});
