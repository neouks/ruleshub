import request from './request';
import type { AxiosResponse } from 'axios';

export const importPocs = (formData: FormData) => {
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
