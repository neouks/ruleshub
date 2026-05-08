import { defineStore } from 'pinia';
import { login } from '@/api/auth';
import type { LoginRequest, LoginResponse } from '@/types/api';

export const useUserStore = defineStore('user', {
    state: () => ({
        token: localStorage.getItem('token') || '',
        userInfo: null as Record<string, unknown> | null,
    }),
    actions: {
        setToken(token: string) {
            this.token = token;
            localStorage.setItem('token', token);
        },
        clearToken() {
            this.token = '';
            localStorage.removeItem('token');
        },
        setUserInfo(info: Record<string, unknown> | null) {
            this.userInfo = info;
        },
        async login(loginForm: LoginRequest): Promise<LoginResponse> {
            const res = await login(loginForm);
            this.setToken(res.token);
            return res;
        },
    },
});
