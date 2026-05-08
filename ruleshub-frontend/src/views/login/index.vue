<template>
  <div class="login-container">
    <div class="background-decor">
      <div class="circle circle-1"></div>
      <div class="circle circle-2"></div>
    </div>
    
    <div class="login-card">
      <div class="login-header">
        <h1 class="title">规则聚合平台</h1>
        <p class="subtitle">POC管理与扫描系统</p>
      </div>

      <a-form
        :model="loginForm"
        name="login"
        class="login-form"
        @finish="handleLogin"
      >
        <a-form-item
          name="username"
          :rules="[{ required: true, message: '请输入用户名！' }]"
        >
          <a-input
            v-model:value="loginForm.username"
            placeholder="用户名"
            size="large"
          >
            <template #prefix><user-outlined /></template>
          </a-input>
        </a-form-item>

        <a-form-item
          name="password"
          :rules="[{ required: true, message: '请输入密码！' }]"
        >
          <a-input-password
            v-model:value="loginForm.password"
            placeholder="密码"
            size="large"
          >
            <template #prefix><lock-outlined /></template>
          </a-input-password>
        </a-form-item>

        <a-form-item>
          <a-button
            type="primary"
            html-type="submit"
            class="login-button"
            size="large"
            :loading="loading"
            block
          >
            登录
          </a-button>
        </a-form-item>
      </a-form>

      <div class="login-footer">
        <p>&copy; 2023 RulesHub 安全团队</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { message } from 'ant-design-vue';
import { UserOutlined, LockOutlined } from '@ant-design/icons-vue';
import { useUserStore } from '@/store/user';
import { getErrorMessage } from '@/utils/error';

const router = useRouter();
const route = useRoute();
const userStore = useUserStore();
const loading = ref(false);

const loginForm = reactive({
  username: '',
  password: '',
});

const handleLogin = async () => {
  loading.value = true;
  try {
    await userStore.login(loginForm);
    message.success('登录成功');
    const redirect = typeof route.query.redirect === 'string' && route.query.redirect.trim()
      ? route.query.redirect
      : '/dashboard';
    router.push(redirect);
  } catch (error: unknown) {
    console.error('Login failed', error);
    message.error(getErrorMessage(error, '用户名或密码错误'));
  } finally {
    loading.value = false;
  }
};
</script>

<style lang="scss" scoped>
.login-container {
  height: 100vh;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  background: $body-bg;
  overflow: hidden;
  position: relative;

  &::before {
    content: '';
    position: absolute;
    inset: 0;
    background:
      linear-gradient(135deg, rgba(22, 119, 255, 0.08), transparent 42%),
      linear-gradient(315deg, rgba(14, 165, 233, 0.08), transparent 38%);
    pointer-events: none;
  }

  &::after {
    display: none;
    
    .circle {
      position: absolute;
      border-radius: 50%;
      filter: blur(80px);
      z-index: 1;

      &-1 {
        width: 400px;
        height: 400px;
        background: rgba($primary-color, 0.3);
        top: -100px;
        right: -100px;
      }

      &-2 {
        width: 300px;
        height: 300px;
        background: rgba($success-color, 0.2);
        bottom: -50px;
        left: -50px;
      }
    }
  }

  .background-decor {
    display: none;
    
    .circle {
      position: absolute;
      border-radius: 50%;
      filter: blur(80px);
      z-index: 1;

      &-1 {
        width: 400px;
        height: 400px;
        background: rgba($primary-color, 0.3);
        top: -100px;
        right: -100px;
      }

      &-2 {
        width: 300px;
        height: 300px;
        background: rgba($success-color, 0.2);
        bottom: -50px;
        left: -50px;
      }
    }
  }

  .login-card {
    width: 400px;
    padding: 44px 42px 32px;
    background: $surface-bg;
    border: 1px solid $border-color;
    border-radius: 0;
    box-shadow: none;
    z-index: 10;
    text-align: center;

    .login-header {
      margin-bottom: 34px;
      
      .title {
        color: $text-color;
        font-size: 28px;
        font-weight: 700;
        margin-bottom: 8px;
        letter-spacing: 0;
      }

      .subtitle {
        color: $text-color-secondary;
        font-size: 14px;
        margin: 0;
      }
    }

    .login-form {
      :deep(.ant-input-affix-wrapper) {
        height: 44px;
        background: $surface-bg;
        border-color: $border-color;
        border-radius: 0;
        color: $text-color;
        box-shadow: none;
        
        .ant-input {
          background: transparent;
          color: $text-color;
          &::placeholder {
            color: $text-color-muted;
          }
        }

        .anticon {
          color: $text-color-muted;
        }

        &.ant-input-affix-wrapper-focused,
        &:hover {
          border-color: $primary-color;
          box-shadow: none;
        }
      }

      .login-button {
        height: 44px;
        border-radius: 0;
        font-weight: 600;
        background: $primary-color;
        border: none;
        box-shadow: none;

        &:hover {
          background: $primary-600;
          box-shadow: none;
        }
      }
    }

    .login-footer {
      margin-top: 26px;
      color: $text-color-muted;
      font-size: 12px;

      p {
        margin: 0;
      }
    }
  }
}

@media (max-width: 520px) {
  .login-container {
    align-items: stretch;
    padding: 18px;

    .login-card {
      width: 100%;
      margin: auto 0;
      padding: 34px 24px 26px;
    }
  }
}
</style>
