<template>
  <el-container class="layout-container">
    <el-aside :width="isCollapse ? '64px' : '220px'" class="layout-aside">
      <div class="logo">
        <el-icon :size="24" color="#409eff"><Monitor /></el-icon>
        <span v-show="!isCollapse">OpsLite</span>
      </div>
      <el-menu
        :default-active="currentPath"
        :collapse="isCollapse"
        router
        background-color="#001529"
        text-color="#ffffffa6"
        active-text-color="#409eff"
      >
        <el-menu-item v-for="item in menuItems" :key="item.path" :index="item.path">
          <el-icon><component :is="item.icon" /></el-icon>
          <template #title>{{ t(item.titleKey) }}</template>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="layout-header">
        <el-icon class="collapse-btn" @click="isCollapse = !isCollapse">
          <Fold v-if="!isCollapse" />
          <Expand v-else />
        </el-icon>
        <div class="header-right">
          <el-select
            v-model="currentLocale"
            size="small"
            style="width: 100px; margin-right: 16px;"
            @change="changeLocale"
          >
            <el-option
              v-for="loc in locales"
              :key="loc.code"
              :label="loc.name"
              :value="loc.code"
            />
          </el-select>
          <el-dropdown @command="handleCommand">
            <span class="el-dropdown-link">
              <el-icon><User /></el-icon>
              {{ t('common.login') }}
              <el-icon class="el-icon--right"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="logout">{{ t('common.logout') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="layout-main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { locales } from '../locales'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const isCollapse = ref(false)
const currentLocale = ref(localStorage.getItem('locale') || 'en')

const currentPath = computed(() => route.path)

const menuItems = [
  { path: '/dashboard', titleKey: 'menu.dashboard', icon: 'Monitor' },
  { path: '/deploy', titleKey: 'menu.deploy', icon: 'Upload' },
  { path: '/dsl', titleKey: 'menu.dsl', icon: 'Document' },
  { path: '/scheduler', titleKey: 'menu.scheduler', icon: 'Timer' },
  { path: '/system', titleKey: 'menu.system', icon: 'Setting' }
]

const changeLocale = (lang) => {
  localStorage.setItem('locale', lang)
  location.reload()
}

const handleCommand = (command) => {
  if (command === 'logout') {
    localStorage.removeItem('token')
    router.push('/login')
  }
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.layout-aside {
  background: #001529;
  transition: width 0.3s;
  overflow: hidden;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: white;
  font-size: 18px;
  font-weight: bold;
  border-bottom: 1px solid #ffffff1a;
}

.el-menu {
  border-right: none;
}

.layout-header {
  background: white;
  display: flex;
  align-items: center;
  justify-content: space-between;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
  padding: 0 20px;
}

.collapse-btn {
  font-size: 20px;
  cursor: pointer;
  color: #606266;
}

.collapse-btn:hover {
  color: #409eff;
}

.header-right {
  display: flex;
  align-items: center;
}

.el-dropdown-link {
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  color: #606266;
}

.layout-main {
  background: #f0f2f5;
  padding: 20px;
}
</style>
