<template>
  <div class="deploy">
    <el-tabs v-model="activeTab">
      <el-tab-pane :label="t('deploy.jarTab')" name="jar">
        <el-card>
          <el-form :model="jarForm" label-width="120px">
            <el-form-item :label="t('deploy.targetPath')">
              <el-upload
                ref="jarUpload"
                :auto-upload="false"
                :limit="1"
                accept=".jar"
                :on-change="handleJarFileChange"
              >
                <el-button type="primary">{{ t('deploy.selectJar') }}</el-button>
                <template #tip>
                  <div class="el-upload__tip">{{ t('deploy.jarTip') }}</div>
                </template>
              </el-upload>
            </el-form-item>
            <el-form-item :label="t('deploy.targetPath')">
              <el-input v-model="jarForm.targetPath" :placeholder="t('deploy.targetPathPlaceholder')" />
            </el-form-item>
            <el-form-item :label="t('deploy.startCmd')">
              <el-input v-model="jarForm.startCmd" :placeholder="t('deploy.startCmdPlaceholder')" />
            </el-form-item>
            <el-form-item :label="t('deploy.healthUrl')">
              <el-input v-model="jarForm.healthUrl" :placeholder="t('deploy.healthUrlPlaceholder')" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="deploying" @click="handleJarDeploy">
                {{ deploying ? t('deploy.deploying') : t('deploy.startDeploy') }}
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <el-tab-pane :label="t('deploy.staticTab')" name="static">
        <el-card>
          <el-form :model="staticForm" label-width="120px">
            <el-form-item :label="t('deploy.targetPath')">
              <el-upload
                ref="staticUpload"
                :auto-upload="false"
                :limit="1"
                accept=".zip,.tar.gz,.tgz"
                :on-change="handleStaticFileChange"
              >
                <el-button type="primary">{{ t('deploy.selectPackage') }}</el-button>
                <template #tip>
                  <div class="el-upload__tip">{{ t('deploy.archiveTip') }}</div>
                </template>
              </el-upload>
            </el-form-item>
            <el-form-item :label="t('deploy.targetPath')">
              <el-input v-model="staticForm.targetPath" :placeholder="t('deploy.staticTargetPlaceholder')" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="deploying" @click="handleStaticDeploy">
                {{ deploying ? t('deploy.deploying') : t('deploy.startDeploy') }}
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <el-card style="margin-top: 20px;" v-if="currentTaskId">
      <template #header>
        <div class="card-header">
          <span>{{ t('deploy.logs') }}</span>
          <el-tag :type="deployStatus === 'success' ? 'success' : deployStatus === 'failed' ? 'danger' : 'warning'">
            {{ deployStatus === 'success' ? t('deploy.completed') : deployStatus === 'failed' ? t('deploy.failedStatus') : t('deploy.runningStatus') }}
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
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { deployApi } from '../api'

const { t } = useI18n()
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
    ElMessage.warning(t('deploy.pleaseSelectFile'))
    return
  }
  if (!jarForm.value.targetPath) {
    ElMessage.warning(t('deploy.pleaseEnterTarget'))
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
    ElMessage.success(t('deploy.deployStarted'))
  } catch (e) {
    ElMessage.error(t('deploy.deployFailed'))
  } finally {
    deploying.value = false
  }
}

const handleStaticDeploy = async () => {
  if (!staticForm.value.file) {
    ElMessage.warning(t('deploy.pleaseSelectFile'))
    return
  }
  if (!staticForm.value.targetPath) {
    ElMessage.warning(t('deploy.pleaseEnterTarget'))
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
    ElMessage.success(t('deploy.deployStarted'))
  } catch (e) {
    ElMessage.error(t('deploy.deployFailed'))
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
  return new Date(dateStr).toLocaleTimeString()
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
