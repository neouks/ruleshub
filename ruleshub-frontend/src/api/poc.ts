import request from './request';
import type { POC, PageResult, PocShareCreateRequest, PocShareCreateResponse, PocShareGetResponse } from '@/types/api';

export interface PocListQuery {
    page?: number;
    page_size?: number;
    keyword?: string;
    content?: string;
    source?: string;
    category?: string;
    severity?: string;
    tags?: string;
    start_date?: string;
    end_date?: string;
    sort_field?: string;
    sort_order?: string;
}

export const listPocs = (params: PocListQuery) => {
    return request.get<unknown, PageResult<POC>>('/pocs', { params });
};

export const listPocCategories = (keyword?: string) => {
    return request.get('/pocs/categories', {
        params: {
            keyword: keyword?.trim() || undefined,
        },
    });
};

export const createPocCategory = (path: string) => {
    return request.post('/pocs/categories', {
        path: path.trim(),
    });
};

export const updatePocCategory = (oldPath: string, newPath: string) => {
    return request.put('/pocs/categories', {
        old_path: oldPath.trim(),
        new_path: newPath.trim(),
    });
};

export const deletePocCategory = (path: string) => {
    return request.delete('/pocs/categories', {
        params: {
            path: path.trim(),
        },
    });
};

export const getPocDetail = (id: string) => {
    return request.get<unknown, POC>(`/pocs/${id}`);
};

export const createPocShare = (id: string, payload: PocShareCreateRequest = {}) => {
    return request.post<unknown, PocShareCreateResponse>(`/pocs/${id}/share`, payload);
};

export const getSharedPocDetail = (id: string, token: string) => {
    return request.get<unknown, PocShareGetResponse>(`/pocs/${id}/share`, {
        params: { token },
    });
};

export const createPoc = (content: string, category?: string) => {
    return request.post<unknown, POC>('/pocs', {
        content,
        category: category?.trim() || undefined,
    });
};

export const updatePoc = (id: string, content: string) => {
    return request.put<unknown, POC>(`/pocs/${id}`, { content });
};

export const deletePoc = (id: string) => {
    return request.delete(`/pocs/${id}`);
};

export const testPoc = (poc_id: string, target: string) => {
    return request.post<unknown, { result: string }>('/pocs/test', { poc_id, target });
};
