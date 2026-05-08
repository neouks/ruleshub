import type { AxiosResponse } from 'axios';
import request from './request';
import type { Dictionary } from '@/types/api';

export interface DictionaryListQuery {
  page?: number;
  page_size?: number;
  keyword?: string;
  category?: string;
}

export interface DictionarySavePayload {
  name: string;
  category?: string;
  type?: string;
  description?: string;
  content_text?: string;
  content?: string[];
}

export const listDictionaries = (params: DictionaryListQuery) => {
  return request.get('/dictionaries', { params });
};

export const getDictionaryDetail = (id: string) => {
  return request.get(`/dictionaries/${id}`);
};

export const createDictionary = (data: DictionarySavePayload) => {
  return request.post('/dictionaries', data);
};

export const updateDictionary = (id: string, data: DictionarySavePayload) => {
  return request.put(`/dictionaries/${id}`, data);
};

export const deleteDictionary = (id: string) => {
  return request.delete(`/dictionaries/${id}`);
};

export const listDictionaryCategories = (keyword = '') => {
  return request.get('/dictionaries/categories', {
    params: { keyword: keyword.trim() || undefined },
  });
};

export const createDictionaryCategory = (name: string) => {
  return request.post('/dictionaries/categories', { name });
};

export const updateDictionaryCategory = (oldName: string, newName: string) => {
  return request.put('/dictionaries/categories', {
    old_name: oldName,
    new_name: newName,
  });
};

export const deleteDictionaryCategory = (name: string) => {
  return request.delete('/dictionaries/categories', {
    params: { name },
  });
};

export const importDictionary = (formData: FormData) => {
  return request.post('/dictionaries/import', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
};

export const exportDictionaries = (params: { name: string }) => {
  return request.get<unknown, AxiosResponse<Blob>>('/dictionaries/export', {
    params,
    responseType: 'blob',
  });
};

export type { Dictionary };
