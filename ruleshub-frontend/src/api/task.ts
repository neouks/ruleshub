import request from './request';
import type {
  PageResult,
  ScanTask,
  ScanTaskCreateRequest,
  ScanTaskCreateResponse,
  ScanTaskStatus,
  ScanTool,
  ScanToolStatus,
  ScanToolType,
} from '@/types/api';

export interface ScanTaskListQuery {
  page?: number;
  page_size?: number;
  status?: ScanTaskStatus | '';
  keyword?: string;
}

export const listScanTools = (params?: { status?: ScanToolStatus }) => {
  return request.get<unknown, { items: ScanTool[] }>('/scan-tools', { params });
};

export interface ScanToolSaveRequest {
  name: string;
  display_name: string;
  type: ScanToolType;
  status?: ScanToolStatus;
  command?: string;
  args?: string[];
  version?: string;
  description?: string;
}

export const saveScanTool = (data: ScanToolSaveRequest) => {
  return request.post<unknown, ScanTool>('/scan-tools', data);
};

export const updateScanToolStatus = (name: string, status: ScanToolStatus) => {
  return request.put<unknown, ScanTool>(`/scan-tools/${encodeURIComponent(name)}/status`, { status });
};

export const listScanTasks = (params: ScanTaskListQuery) => {
  return request.get<unknown, PageResult<ScanTask>>('/scans', { params });
};

export const getScanTaskDetail = (id: string) => {
  return request.get<unknown, ScanTask>(`/scans/${id}`);
};

export const createScanTask = (data: ScanTaskCreateRequest) => {
  return request.post<unknown, ScanTaskCreateResponse>('/scans', data);
};
