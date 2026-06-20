<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card shadow="hover" class="metric-card">
          <template #header>
            <div class="card-header">
              <el-icon><Cpu /></el-icon>
              <span>{{ t('dashboard.cpu') }}</span>
            </div>
          </template>
          <div class="metric-value">
            <el-progress
              type="dashboard"
              :percentage="metrics.cpu?.overall || 0"
              :format="(p) => Math.round(p) + '%'"
              :color="getProgressColor(metrics.cpu?.overall || 0)"
            />
          </div>
          <div class="metric-detail" v-if="metrics.cpu?.cores">
            {{ t('dashboard.cores') }}: {{ metrics.cpu.cores.length }}
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="metric-card">
          <template #header>
            <div class="card-header">
              <el-icon><Coin /></el-icon>
              <span>{{ t('dashboard.memory') }}</span>
            </div>
          </template>
          <div class="metric-value">
            <el-progress
              type="dashboard"
              :percentage="metrics.memory?.used_pct || 0"
              :format="(p) => Math.round(p) + '%'"
              :color="getProgressColor(metrics.memory?.used_pct || 0)"
            />
          </div>
          <div class="metric-detail" v-if="metrics.memory">
            {{ formatBytes(metrics.memory.used) }} / {{ formatBytes(metrics.memory.total) }}
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="metric-card">
          <template #header>
            <div class="card-header">
              <el-icon><Coin /></el-icon>
              <span>{{ t('dashboard.disk') }}</span>
            </div>
          </template>
          <div class="metric-value">
            <el-progress
              type="dashboard"
              :percentage="mainDisk?.used_pct || 0"
              :format="(p) => Math.round(p) + '%'"
              :color="getProgressColor(mainDisk?.used_pct || 0)"
            />
          </div>
          <div class="metric-detail" v-if="mainDisk">
            {{ formatBytes(mainDisk.used) }} / {{ formatBytes(mainDisk.total) }}
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="metric-card">
          <template #header>
            <div class="card-header">
              <el-icon><Connection /></el-icon>
              <span>{{ t('dashboard.network') }}</span>
            </div>
          </template>
          <div class="network-stats">
            <div class="stat-item">
              <el-icon color="#67c23a"><Top /></el-icon>
              <span>{{ formatBytes(metrics.net?.bytes_sent || 0) }}</span>
            </div>
            <div class="stat-item">
              <el-icon color="#409eff"><Bottom /></el-icon>
              <span>{{ formatBytes(metrics.net?.bytes_recv || 0) }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="24">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <el-icon><List /></el-icon>
              <span>{{ t('dashboard.recentDeploy') }}</span>
            </div>
          </template>
          <el-table :data="deployHistory" stripe style="width: 100%">
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column :label="t('dashboard.type')" width="120">
              <template #default="{ row }">
                <el-tag :type="getTypeTag(row.type)">
                  {{ getTypeLabel(row.type) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="name" :label="t('dashboard.name')" />
            <el-table-column :label="t('dashboard.status')" width="100">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)">
                  {{ getStatusText(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" :label="t('dashboard.time')" width="180">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column :label="t('common.操作')" width="100">
              <template #default="{ row }">
                <el-button
                  type="primary"
                  link
                  :disabled="row.status !== 'success'"
                  @click="handleRollback(row.id)"
                >
                  {{ t('dashboard.rollback') }}
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { systemApi, deployApi } from '../api'

const { t } = useI18n()
const metrics = ref({})
const deployHistory = ref([])
let ws = null

const mainDisk = computed(() => {
  if (metrics.value.disk?.partitions?.length > 0) {
    return metrics.value.disk.partitions[0]
  }
  return null
})

const getProgressColor = (percentage) => {
  if (percentage < 60) return '#67c23a'
  if (percentage < 80) return '#e6a23c'
  return '#f56c6c'
}

const getTypeTag = (type) => {
  const map = { jar: 'primary', static: 'success', binary: 'warning', docker: 'info', script: 'danger' }
  return map[type] || 'info'
}

const getTypeLabel = (type) => {
  const map = { jar: t('dashboard.jarDeploy'), static: t('dashboard.staticDeploy'), binary: t('dashboard.binaryDeploy'), docker: t('dashboard.dockerDeploy'), script: t('dashboard.scriptDeploy') }
  return map[type] || type
}

const formatBytes = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString()
}

const getStatusType = (status) => {
  const map = { success: 'success', failed: 'danger', running: 'warning' }
  return map[status] || 'info'
}

const getStatusText = (status) => {
  const map = { success: t('dashboard.success'), failed: t('dashboard.failed'), running: t('dashboard.running') }
  return map[status] || status
}

const connectWebSocket = () => {
  ws = systemApi.metrics()
  ws.onmessage = (event) => {
    try {
      metrics.value = JSON.parse(event.data)
    } catch (e) {}
  }
  ws.onerror = () => {
    setTimeout(connectWebSocket, 3000)
  }
  ws.onclose = () => {
    setTimeout(connectWebSocket, 3000)
  }
}

const loadHistory = async () => {
  try {
    deployHistory.value = await deployApi.history() || []
  } catch (e) {}
}

const handleRollback = async (id) => {
  try {
    await ElMessageBox.confirm(t('dashboard.confirmRollback'), t('common.confirm'), {
      type: 'warning'
    })
    await deployApi.rollback(id)
    ElMessage.success(t('common.success'))
    loadHistory()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(t('common.error'))
    }
  }
}

onMounted(() => {
  connectWebSocket()
  loadHistory()
})

onUnmounted(() => {
  if (ws) {
    ws.close()
  }
})
</script>

<style scoped>
.metric-card {
  height: 240px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
}

.metric-value {
  display: flex;
  justify-content: center;
  padding: 10px 0;
}

.metric-detail {
  text-align: center;
  color: #909399;
  font-size: 13px;
}

.network-stats {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding: 20px 0;
}

.stat-item {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-size: 18px;
  font-weight: 500;
}
</style>
