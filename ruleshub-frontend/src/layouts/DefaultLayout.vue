<template>
  <a-layout class="layout-container">
    <a-layout-header class="header">
      <div class="header-left">
        <div class="logo-block" @click="handleMenuClick('dashboard')">
          <img class="logo-image" src="/vite.svg" alt="RulesHub" />
          <span class="brand-text">RulsHub</span>
        </div>
      </div>

      <div class="header-right">
        <span class="context-tag">Security Console</span>
        <a-dropdown>
          <span class="user-name">
            <user-outlined />
            Admin
            <down-outlined />
          </span>
          <template #overlay>
            <a-menu>
              <a-menu-item @click="handleLogout">退出登录</a-menu-item>
            </a-menu>
          </template>
        </a-dropdown>
      </div>
    </a-layout-header>

    <div class="sub-header">
      <div class="tabs">
        <div
          v-for="item in menuItems"
          :key="item.key"
          class="tab-item"
          :class="{ active: selectedKeys.includes(item.key) }"
          @click="handleMenuClick(item.key)"
        >
          {{ item.title }}
        </div>
      </div>
    </div>

    <a-layout-content class="content-wrapper">
      <div class="main-content">
        <router-view />
      </div>
    </a-layout-content>
  </a-layout>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useUserStore } from '@/store/user';
import { UserOutlined, DownOutlined } from '@ant-design/icons-vue';

const router = useRouter();
const route = useRoute();
const userStore = useUserStore();
const selectedKeys = ref<string[]>(['dashboard']);

const menuItems = [
  { key: 'dashboard', title: '数据看板' },
  { key: 'poc', title: 'POC列表' },
  { key: 'fingerprint', title: '产品指纹' },
  { key: 'dictionary', title: '字典管理' },
  { key: 'task', title: '扫描任务' },
];

const resolveMenuKey = (path: string) => {
  const key = path.split('/')[1] || 'dashboard';
  const exists = menuItems.some((item) => item.key === key);
  return exists ? key : 'dashboard';
};

watch(
  () => route.path,
  (path) => {
    selectedKeys.value = [resolveMenuKey(path)];
  },
  { immediate: true }
);

const handleMenuClick = (key: string) => {
  router.push(`/${key}`);
};

const handleLogout = () => {
  userStore.clearToken();
  router.push('/login');
};
</script>

<style lang="scss" scoped>
.layout-container {
  min-height: 100vh;
  background: transparent;
}

.header {
  height: $header-height;
  padding: 0 24px;
  background: $header-bg;
  border-bottom: 1px solid $header-border-color;
  display: flex;
  justify-content: space-between;
  align-items: center;

  .header-left {
    min-width: 0;
    background: transparent;
  }

  .logo-block {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    user-select: none;

    .logo-image {
      width: 34px;
      height: 34px;
      display: block;
      object-fit: contain;
      background: transparent;
    }
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .brand-text {
    font-size: 18px;
    font-weight: 600;
    color: #e2e8f0;
    line-height: 1;
  }

  .context-tag {
    padding: 4px 10px;
    border-radius: 0;
    background: rgba(22, 119, 255, 0.2);
    border: 1px solid rgba(96, 165, 250, 0.4);
    color: #bfdbfe;
    font-size: 12px;
    line-height: 1.2;
    white-space: nowrap;
  }

  .user-name {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: #e2e8f0;
    cursor: pointer;
  }
}

.sub-header {
  height: 50px;
  padding: 0 24px;
  border-bottom: 1px solid $border-color;
  background: rgba(255, 255, 255, 0.92);
  backdrop-filter: blur(10px);
  position: sticky;
  top: 0;
  z-index: 90;
  display: flex;
  align-items: center;
  overflow-x: auto;
  overflow-y: hidden;

  .tabs {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-width: max-content;
    height: 100%;
  }

  .tab-item {
    height: calc(100% - 10px);
    padding: 0 14px;
    border-radius: 5px;
    display: inline-flex;
    align-items: center;
    font-size: 13px;
    font-weight: 500;
    color: $text-color-secondary;
    cursor: pointer;
    transition: all 0.2s ease;

    &:hover {
      color: $primary-color;
      background: rgba($primary-color, 0.08);
    }

    &.active {
      color: $primary-color;
      background: transparent;
      border: 1px solid rgba($primary-color, 0.45);
      box-shadow: none;
    }
  }
}

.content-wrapper {
  padding: 20px 24px 28px;
}

.main-content {
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
}

@media (max-width: 992px) {
  .header {
    padding: 0 16px;

    .context-tag {
      display: none;
    }
  }

  .sub-header {
    padding: 0 12px;
  }

  .content-wrapper {
    padding: 14px 12px 20px;
  }
}

@media (max-width: 640px) {
  .header {
    .logo-image {
      width: 30px;
      height: 30px;
    }
  }

  .sub-header {
    height: 46px;

    .tab-item {
      padding: 0 12px;
      font-size: 12px;
    }
  }
}
</style>
