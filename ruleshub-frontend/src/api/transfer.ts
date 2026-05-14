import request from './request';
import type { AxiosResponse } from 'axios';

export interface PocImportStartResponse {
    id: string;
    status: string;
    source: string;
    mode: string;
    total: number;
    processed: number;
    imported: number;
    failed: number;
    duplicates: number;
    items?: PocImportItem[];
    started_at?: string;
    finished_at?: string;
    error?: string;
}

export interface PocImportItem {
    name: string;
    status: string;
    error?: string;
}

export type PocImportStatusResponse = PocImportStartResponse;

export const importPocs = (formData: FormData) => {
    return request.post<unknown, PocImportStartResponse>('/pocs/import', formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
    });
};

export const getPocImportStatus = () => {
    return request.get<unknown, PocImportStatusResponse>('/pocs/import/status');
};

export const cancelPocImport = () => {
    return request.post<unknown, PocImportStatusResponse>('/pocs/import/cancel');
};

export const importPocsLegacy = (formData: FormData) => {
    return request.post('/pocs/import', formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
    });
};

export const exportPocs = (ids: string[]) => {
    return request.post<unknown, AxiosResponse<Blob>>('/pocs/export', {
        ids,
    }, {
        responseType: 'blob',
    });
};

export const importFingerprints = (formData: FormData) => {
    return request.post('/fingerprints/import', formData, {
        headers: { 'Content-Type': 'multipart/form-data' }
    });
};

export const exportFingerprints = (keyword?: string) => {
    return request.get<unknown, AxiosResponse<Blob>>('/fingerprints/export', {
        params: { keyword: keyword?.trim() || undefined },
        responseType: 'blob',
    });
};
