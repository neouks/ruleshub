import axios, { type InternalAxiosRequestConfig, type AxiosResponse } from 'axios';
import { message } from 'ant-design-vue';

const service = axios.create({
    baseURL: import.meta.env.VITE_API_URL || '/api/v1',
    timeout: 10000,
});

interface ApiEnvelope<T = unknown> {
    code: number;
    msg?: string;
    data: T;
}

const isApiEnvelope = (value: unknown): value is ApiEnvelope => {
    if (!value || typeof value !== 'object') return false;
    const payload = value as Record<string, unknown>;
    return typeof payload.code === 'number' && 'data' in payload;
};

const redirectToLogin = () => {
    localStorage.removeItem('token');
    if (window.location.pathname !== '/login') {
        window.location.href = '/login';
    }
};

// Request Interceptor
service.interceptors.request.use(
    (config: InternalAxiosRequestConfig) => {
        const token = localStorage.getItem('token');
        if (token) {
            config.headers['Authorization'] = `Bearer ${token}`;
        }
        return config;
    },
    (error) => {
        return Promise.reject(error);
    }
);

// Response Interceptor
service.interceptors.response.use(
    (response: AxiosResponse) => {
        const responseType = response.config.responseType;
        if (responseType === 'blob' || responseType === 'arraybuffer') {
            return response;
        }

        const payload = response.data;
        if (isApiEnvelope(payload)) {
            if (payload.code !== 200 && payload.code !== 201) {
                const errorMessage = payload.msg || '请求失败';
                message.error(errorMessage);
                if (payload.code === 401) {
                    redirectToLogin();
                }
                return Promise.reject(new Error(errorMessage));
            }
            return payload.data;
        }

        return payload;
    },
    (error) => {
        const { response } = error;
        if (response) {
            switch (response.status) {
                case 401:
                    if (!error.config.url?.endsWith('/login') && window.location.pathname !== '/login') {
                        message.error('会话已过期，请重新登录');
                        redirectToLogin();
                    } else if (error.config.url?.endsWith('/login')) {
                        message.error(response.data?.msg || '登录失败，请检查账号密码');
                    }
                    break;
                case 403:
                    message.error('无访问权限');
                    break;
                case 404:
                    message.error('请求资源不存在');
                    break;
                case 500:
                    message.error('服务器内部错误');
                    break;
                default:
                    message.error(response.data?.msg || `请求失败（${response.status}）`);
            }
        } else {
            message.error('网络异常或请求超时');
        }
        return Promise.reject(error);
    }
);

export default service;
