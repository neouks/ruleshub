import request from './request';
import type { POC, PageResult, PocShareCreateRequest, PocShareCreateResponse, PocShareGetResponse, PocTestResponse } from '@/types/api';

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

export interface NucleiTemplateUpdateResult {
    remote_count: number;
    local_count: number;
    new_count: number;
    pulled: number;
    created: number;
    updated: number;
    deleted: number;
    skipped: number;
    failed: number;
    unchanged: boolean;
    severities?: string[];
}

export interface NucleiTemplateUpdateCheckResult {
    remote_count: number;
    local_count: number;
    new_count: number;
    unchanged: boolean;
    items?: NucleiTemplateUpdateItem[];
    severities?: string[];
}

export interface NucleiTemplateUpdateItem {
    file_path: string;
    name: string;
    status: 'pending' | 'running' | 'success' | 'skipped' | 'failed' | 'cancelled' | string;
    error?: string;
}

export interface NucleiTemplateUpdateJob {
    id: string;
    status: 'idle' | 'running' | 'canceling' | 'cancelled' | 'completed' | 'completed_with_errors' | string;
    remote_count: number;
    local_count: number;
    new_count: number;
    pulled: number;
    created: number;
    updated: number;
    skipped: number;
    failed: number;
    items?: NucleiTemplateUpdateItem[];
    severities?: string[];
    error?: string;
    started_at?: string;
    finished_at?: string;
}

export interface NucleiTemplateUpdatePayload {
    severities?: string[];
}

export const checkNucleiTemplatesUpdate = (params?: NucleiTemplateUpdatePayload) => {
    const normalized = Array.isArray(params?.severities)
        ? params!.severities
            .map((item) => String(item || '').trim().toLowerCase())
            .filter((item, index, list) => item && list.indexOf(item) === index)
        : [];
    return request.get<unknown, NucleiTemplateUpdateCheckResult>(
        '/pocs/nuclei-templates/check',
        {
            params: normalized.length
                ? { severity: normalized.join(',') }
                : undefined,
            timeout: 60000,
        },
    );
};

export const startNucleiTemplatesUpdate = (payload?: NucleiTemplateUpdatePayload) => {
    return request.post<unknown, NucleiTemplateUpdateJob>(
        '/pocs/nuclei-templates/start',
        payload,
        { timeout: 60000 },
    );
};

export const getNucleiTemplatesUpdateStatus = () => {
    return request.get<unknown, NucleiTemplateUpdateJob>(
        '/pocs/nuclei-templates/status',
        { timeout: 30000 },
    );
};

export const cancelNucleiTemplatesUpdate = () => {
    return request.post<unknown, NucleiTemplateUpdateJob>(
        '/pocs/nuclei-templates/cancel',
        undefined,
        { timeout: 30000 },
    );
};

export const updateNucleiTemplates = (payload?: NucleiTemplateUpdatePayload) => {
    return request.post<unknown, NucleiTemplateUpdateResult>(
        '/pocs/nuclei-templates/update',
        payload,
        { timeout: 300000 },
    );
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
    return request.post<unknown, PocTestResponse>('/pocs/test', { poc_id, target }, { timeout: 70000 });
};
