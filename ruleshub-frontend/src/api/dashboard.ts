import request from './request';
import type { DashboardStats } from '@/types/api';

/**
 * 获取仪表盘统计数据
 * @returns {Promise<DashboardStats>} 统计数据对象 (POC数量, 指纹数量, 字典数量)
 */
export const getDashboardStats = () => {
    return request.get<unknown, DashboardStats>('/dashboard/stats');
};
