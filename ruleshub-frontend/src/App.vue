<template>
  <a-config-provider :theme="appTheme">
    <router-view />
  </a-config-provider>
</template>

<script setup lang="ts">
const appTheme = {
  token: {
    colorPrimary: '#1677ff',
    colorBgLayout: '#f3f6fb',
    colorTextBase: '#0f172a',
    colorTextSecondary: '#64748b',
    colorBorderSecondary: '#dbe6f5',
    borderRadius: 5,
    borderRadiusLG: 5,
    boxShadowSecondary: '0 10px 30px rgba(15, 23, 42, 0.08)',
    fontFamily: '"Monaco", "Menlo", monospace',
  },
  components: {
    Layout: {
      headerBg: '#0f172a',
      bodyBg: 'transparent',
    },
    Card: {
      borderRadiusLG: 5,
    },
    Table: {
      headerBg: 'transparent',
      headerColor: '#1e293b',
      headerSplitColor: 'rgba(148, 163, 184, 0.12)',
      rowHoverBg: 'rgba(148, 163, 184, 0.06)',
    },
    Input: {
      activeBorderColor: '#4096ff',
      hoverBorderColor: '#4096ff',
    },
  },
};
</script>

<style>
#app {
  width: 100%;
  min-height: 100vh;
}
</style>
