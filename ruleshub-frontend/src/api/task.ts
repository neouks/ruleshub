import request from './request';
import type { TaskRequest, TaskResponse, TaskDetail } from '@/types/api';

export const getTaskDetail = (id: string) => {
    return request.get<unknown, TaskDetail>(`/scans/${id}`);
};

export const createTask = (data: TaskRequest) => {
    return request.post<unknown, TaskResponse>('/scans', data);
};
