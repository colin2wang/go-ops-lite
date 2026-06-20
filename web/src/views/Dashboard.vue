<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card shadow="hover" class="metric-card">
          <template #header>
            <div class="card-header">
              <el-icon><Cpu /></el-icon>
              <span>CPU 使用率</span>
            </div>
          </template>
          <div class="metric-value">
            <el-progress
              type="dashboard"
              :percentage="metrics.cpu?.overall || 0"
              :color="getProgressColor(metrics.cpu?.overall || 0)"
            />
          </div>
          <div class="metric-detail" v-if="metrics.cpu?.cores">
            核心数: {{ metrics.cpu.cores.length }}
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="metric-card">
          <template #header>
            <div class="card-header">
              <el-icon><Coin /></el-icon>
              <span>内存使用率</span>
            </div>
          </template>
          <div class="metric-value">
            <el-progress
              type="dashboard"
              :percentage="metrics.memory?.used_pct || 0"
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
              <span>磁盘使用率</span>
            </div>
          </template>
          <div class="metric-value">
            <el-progress
              type="dashboard"
              :percentage="mainDisk?.used_pct || 0"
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
              <span>网络流量</span>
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
              <span>最近部署记录</span>
            </div>
          </template>
          <el-table :data="deployHistory" stripe style="width: 100%">
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column prop="type" label="类型" width="100">
              <template #default="{ row }">
                <el-tag :type="row.type === 'jar' ? 'primary' : 'success'">
                  {{ row.type === 'jar' ? 'JAR 部署' : '静态资源' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)">
                  {{ getStatusText(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="时间" width="180">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button
                  type="primary"
                  link
                  :disabled="row.status !== 'success'"
                  @click="handleRollback(row.id)"
                >
                  回滚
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { systemApi, deployApi } from '../api'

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

const formatBytes = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const getStatusType = (status) => {
  const map = { success: 'success', failed: 'danger', running: 'warning' }
  return map[status] || 'info'
}

const getStatusText = (status) => {
  const map = { success: '成功', failed: '失败', running: '进行中' }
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
    await ElMessageBox.confirm('确定要回滚到此版本吗？', '确认回滚', {
      type: 'warning'
    })
    await deployApi.rollback(id)
    ElMessage.success('回滚成功')
    loadHistory()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('回滚失败')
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
