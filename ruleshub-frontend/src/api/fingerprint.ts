import request from './request';
import type { Fingerprint, PageResult } from '@/types/api';

export interface FingerprintCreateRequest {
  name: string;
  tags?: string[];
  path?: string[];
  dsl: string[];
  condition?: string;
}

export interface FingerprintListQuery {
  page?: number;
  page_size?: number;
  keyword?: string;
  sort_field?: string;
  sort_order?: string;
}

export interface FingerprintUpdateRequest {
  name?: string;
  dsl?: string[];
  tags?: string[];
  path?: string[];
  condition?: string;
}

export const listFingerprints = (params: FingerprintListQuery) => {
  return request.get<unknown, PageResult<Fingerprint>>('/fingerprints', { params });
};

export const getFingerprintDetail = (id: string) => {
  return request.get<unknown, Fingerprint>(`/fingerprints/${id}`);
};

export const createFingerprint = (data: FingerprintCreateRequest) => {
  return request.post<unknown, Fingerprint>('/fingerprints', data);
};

export const updateFingerprint = (id: string, data: FingerprintUpdateRequest) => {
  return request.put<unknown, Fingerprint>(`/fingerprints/${id}`, data);
};

export const deleteFingerprint = (id: string) => {
  return request.delete(`/fingerprints/${id}`);
};
