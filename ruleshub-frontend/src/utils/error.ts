import { isRecord } from '@/utils/object';

export const getErrorMessage = (error: unknown, fallback: string) => {
  if (!isRecord(error)) return fallback;
  const response = isRecord(error.response) ? error.response : {};
  const data = isRecord(response.data) ? response.data : {};
  const msg = typeof data.msg === 'string' && data.msg.trim() ? data.msg.trim() : '';
  if (msg) return msg;
  if (typeof error.message === 'string' && error.message.trim()) {
    return error.message.trim();
  }
  return fallback;
};
