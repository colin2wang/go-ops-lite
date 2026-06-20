<template>
  <div class="system">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('system.title') }}</span>
          <el-button type="primary" @click="loadReport" :loading="loading">
            <el-icon><Refresh /></el-icon> {{ t('common.refresh') }}
          </el-button>
        </div>
      </template>

      <el-descriptions :title="t('system.os')" :column="2" border>
        <el-descriptions-item :label="t('system.os')">{{ report.os || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="t('system.arch')">{{ report.arch || '-' }}</el-descriptions-item>
      </el-descriptions>

      <el-divider>{{ t('system.diskSpace') }}</el-divider>
      <el-table :data="report.disk_info || []" stripe>
        <el-table-column prop="mount" :label="t('system.mountPoint')" />
        <el-table-column :label="t('system.total')">
          <template #default="{ row }">
            {{ formatBytes(row.total) }}
          </template>
        </el-table-column>
        <el-table-column :label="t('system.available')">
          <template #default="{ row }">
            {{ formatBytes(row.free) }}
          </template>
        </el-table-column>
        <el-table-column :label="t('system.usage')">
          <template #default="{ row }">
            <el-progress
              :percentage="row.used_pct"
              :color="getProgressColor(row.used_pct)"
              :stroke-width="10"
            />
          </template>
        </el-table-column>
      </el-table>

      <el-divider>{{ t('system.dependencies') }}</el-divider>
      <el-table :data="report.dependencies || []" stripe>
        <el-table-column prop="name" :label="t('system.toolName')" />
        <el-table-column :label="t('system.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.found ? 'success' : 'danger'">
              {{ row.found ? t('system.installed') : t('system.notInstalled') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="version" :label="t('system.version')">
          <template #default="{ row }">
            {{ row.version || '-' }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { systemApi } from '../api'

const { t } = useI18n()
const report = ref({})
const loading = ref(false)

const formatBytes = (bytes) => {
  if (!bytes) return '-'
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const getProgressColor = (percentage) => {
  if (percentage < 60) return '#67c23a'
  if (percentage < 80) return '#e6a23c'
  return '#f56c6c'
}

const loadReport = async () => {
  loading.value = true
  try {
    report.value = await systemApi.check()
  } catch (e) {
    ElMessage.error(t('system.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadReport()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
