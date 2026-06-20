<template>
  <div class="system">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>环境检测报告</span>
          <el-button type="primary" @click="loadReport" :loading="loading">
            <el-icon><Refresh /></el-icon> 刷新
          </el-button>
        </div>
      </template>

      <el-descriptions title="系统信息" :column="2" border>
        <el-descriptions-item label="操作系统">{{ report.os || '-' }}</el-descriptions-item>
        <el-descriptions-item label="架构">{{ report.arch || '-' }}</el-descriptions-item>
      </el-descriptions>

      <el-divider>磁盘空间</el-divider>
      <el-table :data="report.disk_info || []" stripe>
        <el-table-column prop="mount" label="挂载点" />
        <el-table-column label="总容量">
          <template #default="{ row }">
            {{ formatBytes(row.total) }}
          </template>
        </el-table-column>
        <el-table-column label="可用空间">
          <template #default="{ row }">
            {{ formatBytes(row.free) }}
          </template>
        </el-table-column>
        <el-table-column label="使用率">
          <template #default="{ row }">
            <el-progress
              :percentage="row.used_pct"
              :color="getProgressColor(row.used_pct)"
              :stroke-width="10"
            />
          </template>
        </el-table-column>
      </el-table>

      <el-divider>依赖检查</el-divider>
      <el-table :data="report.dependencies || []" stripe>
        <el-table-column prop="name" label="工具名称" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.found ? 'success' : 'danger'">
              {{ row.found ? '已安装' : '未安装' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="version" label="版本">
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
import { ElMessage } from 'element-plus'
import { systemApi } from '../api'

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
    ElMessage.error('获取环境报告失败')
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
