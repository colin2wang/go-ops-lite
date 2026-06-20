<template>
  <div class="deploy">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="JAR 部署" name="jar">
        <el-card>
          <el-form :model="jarForm" label-width="120px">
            <el-form-item label="JAR 文件">
              <el-upload
                ref="jarUpload"
                :auto-upload="false"
                :limit="1"
                accept=".jar"
                :on-change="handleJarFileChange"
              >
                <el-button type="primary">选择 JAR 文件</el-button>
                <template #tip>
                  <div class="el-upload__tip">支持 .jar 文件</div>
                </template>
              </el-upload>
            </el-form-item>
            <el-form-item label="目标路径">
              <el-input v-model="jarForm.targetPath" placeholder="/opt/app/my-app.jar" />
            </el-form-item>
            <el-form-item label="启动命令">
              <el-input v-model="jarForm.startCmd" placeholder="java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar" />
            </el-form-item>
            <el-form-item label="健康检查 URL">
              <el-input v-model="jarForm.healthUrl" placeholder="http://localhost:8080/health" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="deploying" @click="handleJarDeploy">
                开始部署
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="静态资源部署" name="static">
        <el-card>
          <el-form :model="staticForm" label-width="120px">
            <el-form-item label="资源包">
              <el-upload
                ref="staticUpload"
                :auto-upload="false"
                :limit="1"
                accept=".zip,.tar.gz,.tgz"
                :on-change="handleStaticFileChange"
              >
                <el-button type="primary">选择压缩包</el-button>
                <template #tip>
                  <div class="el-upload__tip">支持 .zip、.tar.gz 格式</div>
                </template>
              </el-upload>
            </el-form-item>
            <el-form-item label="目标路径">
              <el-input v-model="staticForm.targetPath" placeholder="/var/www/html" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="deploying" @click="handleStaticDeploy">
                开始部署
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <el-card style="margin-top: 20px;" v-if="currentTaskId">
      <template #header>
        <div class="card-header">
          <span>部署日志</span>
          <el-tag :type="deployStatus === 'success' ? 'success' : deployStatus === 'failed' ? 'danger' : 'warning'">
            {{ deployStatus === 'success' ? '完成' : deployStatus === 'failed' ? '失败' : '进行中' }}
          </el-tag>
        </div>
      </template>
      <div class="log-container" ref="logContainer">
        <div v-for="(log, index) in logs" :key="index" :class="['log-line', log.level.toLowerCase()]">
          <span class="log-time">{{ formatTime(log.created_at) }}</span>
          <span class="log-level">[{{ log.level }}]</span>
          <span class="log-message">{{ log.message }}</span>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, nextTick, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { deployApi } from '../api'

const activeTab = ref('jar')
const deploying = ref(false)
const currentTaskId = ref(null)
const deployStatus = ref('')
const logs = ref([])
const logContainer = ref(null)

const jarForm = ref({
  file: null,
  targetPath: '',
  startCmd: '',
  healthUrl: ''
})

const staticForm = ref({
  file: null,
  targetPath: ''
})

let logWs = null

const handleJarFileChange = (file) => {
  jarForm.value.file = file.raw
}

const handleStaticFileChange = (file) => {
  staticForm.value.file = file.raw
}

const handleJarDeploy = async () => {
  if (!jarForm.value.file) {
    ElMessage.warning('请选择 JAR 文件')
    return
  }
  if (!jarForm.value.targetPath) {
    ElMessage.warning('请输入目标路径')
    return
  }

  deploying.value = true
  const formData = new FormData()
  formData.append('file', jarForm.value.file)
  formData.append('target_path', jarForm.value.targetPath)
  formData.append('start_cmd', jarForm.value.startCmd)
  formData.append('health_check_url', jarForm.value.healthUrl)

  try {
    const res = await deployApi.deployJar(formData)
    currentTaskId.value = res.task_id
    deployStatus.value = 'running'
    logs.value = []
    connectLogStream()
    ElMessage.success('部署任务已启动')
  } catch (e) {
    ElMessage.error('部署失败')
  } finally {
    deploying.value = false
  }
}

const handleStaticDeploy = async () => {
  if (!staticForm.value.file) {
    ElMessage.warning('请选择资源包')
    return
  }
  if (!staticForm.value.targetPath) {
    ElMessage.warning('请输入目标路径')
    return
  }

  deploying.value = true
  const formData = new FormData()
  formData.append('file', staticForm.value.file)
  formData.append('target_path', staticForm.value.targetPath)

  try {
    const res = await deployApi.deployStatic(formData)
    currentTaskId.value = res.task_id
    deployStatus.value = 'running'
    logs.value = []
    connectLogStream()
    ElMessage.success('部署任务已启动')
  } catch (e) {
    ElMessage.error('部署失败')
  } finally {
    deploying.value = false
  }
}

const connectLogStream = () => {
  if (logWs) {
    logWs.close()
  }
  logWs = deployApi.streamLogs(currentTaskId.value)
  logWs.onmessage = (event) => {
    try {
      const log = JSON.parse(event.data)
      logs.value.push(log)
      nextTick(() => {
        if (logContainer.value) {
          logContainer.value.scrollTop = logContainer.value.scrollHeight
        }
      })
      if (log.message.includes('completed successfully')) {
        deployStatus.value = 'success'
      } else if (log.level === 'ERROR') {
        deployStatus.value = 'failed'
      }
    } catch (e) {}
  }
  logWs.onerror = () => {
    deployStatus.value = 'failed'
  }
  logWs.onclose = () => {
    if (deployStatus.value === 'running') {
      deployStatus.value = 'success'
    }
  }
}

const formatTime = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleTimeString('zh-CN')
}

onUnmounted(() => {
  if (logWs) {
    logWs.close()
  }
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-container {
  height: 300px;
  overflow-y: auto;
  background: #1e1e1e;
  border-radius: 4px;
  padding: 12px;
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-line {
  color: #d4d4d4;
}

.log-line.error {
  color: #f44747;
}

.log-line.warn {
  color: #cca700;
}

.log-line.info {
  color: #4ec9b0;
}

.log-time {
  color: #808080;
  margin-right: 8px;
}

.log-level {
  margin-right: 8px;
  font-weight: bold;
}

.log-message {
  word-break: break-all;
}
</style>
