import request from './request';
import type { LoginRequest, LoginResponse } from '@/types/api';

/**
 * 用户登录接口
 * @param data 登录请求参数 (用户名, 密码)
 * @returns {Promise<LoginResponse>} 包含 Token 的响应对象
 */
export const login = (data: LoginRequest) => {
    return request.post<unknown, LoginResponse>('/login', data);
};
