<template>
  <div class="deploy">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>{{ t('deploy.configs') }}</span>
              <el-button type="primary" size="small" @click="showAddConfig">{{ t('deploy.addConfig') }}</el-button>
            </div>
          </template>
          <div class="config-list">
            <div
              v-for="config in configs"
              :key="config.id"
              :class="['config-item', { active: selectedConfig?.id === config.id }]"
              @click="selectConfig(config)"
            >
              <div class="config-name">{{ config.name }}</div>
              <div class="config-type">
                <el-tag size="small" :type="getTypeTag(config.type)">{{ getTypeLabel(config.type) }}</el-tag>
              </div>
              <div class="config-actions">
                <el-button type="danger" size="small" link @click.stop="deleteConfig(config)">{{ t('common.delete') }}</el-button>
              </div>
            </div>
            <el-empty v-if="configs.length === 0" :description="t('common.noData')" />
          </div>
        </el-card>
      </el-col>

      <el-col :span="18">
        <el-card v-if="showDeployForm">
          <template #header>
            <div class="card-header">
              <span>{{ editingConfig ? t('deploy.editConfig') : t('deploy.addConfig') }}</span>
              <div>
                <el-button type="primary" size="small" @click="saveConfig">{{ t('common.save') }}</el-button>
                <el-button size="small" @click="cancelConfig">{{ t('common.cancel') }}</el-button>
              </div>
            </div>
          </template>

          <el-form :model="configForm" label-width="100px">
            <el-form-item :label="t('deploy.configName')">
              <el-input v-model="configForm.name" :placeholder="t('deploy.configNamePlaceholder')" />
            </el-form-item>
            <el-form-item :label="t('deploy.type')">
              <el-select v-model="configForm.type" style="width: 100%">
                <el-option label="JAR" value="jar" />
                <el-option :label="t('deploy.staticTab')" value="static" />
                <el-option :label="t('deploy.binaryTab')" value="binary" />
                <el-option label="Docker" value="docker" />
                <el-option :label="t('deploy.scriptTab')" value="script" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('deploy.targetPath')">
              <el-input v-model="configForm.target_path" />
            </el-form-item>
            <el-form-item v-if="configForm.type === 'jar' || configForm.type === 'binary'" :label="t('deploy.startCmd')">
              <el-input v-model="configForm.start_cmd" />
            </el-form-item>
            <el-form-item v-if="configForm.type === 'binary'" :label="t('deploy.stopCmd')">
              <el-input v-model="configForm.stop_cmd" />
            </el-form-item>
            <el-form-item v-if="configForm.type === 'jar' || configForm.type === 'binary'" :label="t('deploy.healthUrl')">
              <el-input v-model="configForm.health_check_url" />
            </el-form-item>
          </el-form>

          <el-divider>{{ t('deploy.deployType') }}</el-divider>

          <el-form label-width="100px">
            <el-form-item :label="t('deploy.selectFile')" v-if="configForm.type !== 'script'">
              <el-upload :auto-upload="false" :limit="1" :accept="fileAcceptMap[configForm.type]" :on-change="handleFileChange" :key="configForm.type">
                <el-button type="primary">{{ fileButtonLabel }}</el-button>
                <template #tip><div class="el-upload__tip">{{ fileTip }}</div></template>
              </el-upload>
            </el-form-item>
            <template v-if="configForm.type === 'script'">
              <el-form-item :label="t('deploy.selectFile')">
                <el-upload :auto-upload="false" :limit="1" accept=".sh,.bash" :on-change="handleFileChange" :key="'script-file'">
                  <el-button type="primary">{{ t('deploy.selectScript') }}</el-button>
                  <template #tip><div class="el-upload__tip">{{ t('deploy.scriptTip') }}</div></template>
                </el-upload>
              </el-form-item>
              <el-form-item :label="t('deploy.scriptContent')">
                <el-input v-model="deployForm.scriptContent" type="textarea" :rows="6" placeholder="#!/bin/bash&#10;echo 'Hello World'" />
              </el-form-item>
            </template>
            <el-form-item>
              <el-button type="primary" :loading="deploying" @click="handleDeploy">
                {{ deploying ? t('deploy.deploying') : t('deploy.startDeploy') }}
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card v-else>
          <template #header>
            <div class="card-header">
              <span>{{ t('deploy.deployHistory') }}</span>
            </div>
          </template>

          <el-table :data="deployHistory" stripe style="width: 100%">
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column :label="t('dashboard.type')" width="120">
              <template #default="{ row }">
                <el-tag size="small" :type="getTypeTag(row.type)">{{ getTypeLabel(row.type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="name" :label="t('dashboard.name')" />
            <el-table-column :label="t('dashboard.status')" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 'success' ? 'success' : row.status === 'failed' ? 'danger' : 'warning'" size="small">
                  {{ row.status }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" :label="t('dashboard.time')" width="180">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column :label="t('common.操作')" width="120">
              <template #default="{ row }">
                <el-button type="primary" link @click="viewHistoryLogs(row)">{{ t('deploy.viewLogs') }}</el-button>
                <el-button type="warning" link :disabled="row.status !== 'success'" @click="handleRollback(row.id)">{{ t('dashboard.rollback') }}</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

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
        <div v-for="(log, index) in logs" :key="index" :class="['log-line', log.level?.toLowerCase()]">
          <span class="log-time">{{ formatTime(log.created_at) }}</span>
          <span class="log-level">[{{ log.level }}]</span>
          <span class="log-message">{{ log.message }}</span>
        </div>
      </div>
    </el-card>

    <el-dialog v-model="showLogsDialog" :title="t('deploy.historyLogs')" width="70%">
      <div class="log-container" style="height: 400px;">
        <div v-for="(log, index) in historyLogs" :key="index" :class="['log-line', log.level?.toLowerCase()]">
          <span class="log-time">{{ formatTime(log.created_at) }}</span>
          <span class="log-level">[{{ log.level }}]</span>
          <span class="log-message">{{ log.message }}</span>
        </div>
        <el-empty v-if="historyLogs.length === 0" :description="t('common.noData')" />
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deployApi, deployConfigApi } from '../api'

const { t } = useI18n()
const deploying = ref(false)
const currentTaskId = ref(null)
const deployStatus = ref('')
const logs = ref([])
const logContainer = ref(null)
const configs = ref([])
const selectedConfig = ref(null)
const showDeployForm = ref(false)
const editingConfig = ref(null)
const showLogsDialog = ref(false)
const deployHistory = ref([])
const historyLogs = ref([])

const configForm = ref({ name: '', type: 'jar', target_path: '', start_cmd: '', stop_cmd: '', health_check_url: '' })
const deployForm = ref({ file: null, scriptContent: '' })

const fileAcceptMap = { jar: '.jar', static: '.zip,.tar.gz,.tgz', binary: '', docker: '.zip,.tar.gz,.tgz' }
const fileButtonLabelMap = computed(() => ({
  jar: t('deploy.selectJar'),
  static: t('deploy.selectPackage'),
  binary: t('deploy.selectBinary'),
  docker: t('deploy.selectPackage')
}))
const fileTipMap = computed(() => ({
  jar: t('deploy.jarTip'),
  static: t('deploy.archiveTip'),
  binary: t('deploy.binaryTip'),
  docker: t('deploy.dockerTip')
}))

const fileButtonLabel = computed(() => fileButtonLabelMap.value[configForm.value.type] || '')
const fileTip = computed(() => fileTipMap.value[configForm.value.type] || '')

watch(() => configForm.value.type, () => {
  deployForm.value = { file: null, scriptContent: '' }
})

let logWs = null

const getTypeLabel = (type) => {
  const map = { jar: 'JAR', static: t('deploy.staticTab'), binary: t('deploy.binaryTab'), docker: 'Docker', script: t('deploy.scriptTab') }
  return map[type] || type
}

const getTypeTag = (type) => {
  const map = { jar: 'primary', static: 'success', binary: 'warning', docker: 'info', script: 'danger' }
  return map[type] || 'info'
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString()
}

const formatTime = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleTimeString()
}

const handleFileChange = (file) => {
  deployForm.value.file = file.raw
}

const handleDeploy = async () => {
  const type = configForm.value.type
  if (!deployForm.value.file && type !== 'script') {
    ElMessage.warning(t('deploy.pleaseSelectFile'))
    return
  }
  if (type === 'script' && !deployForm.value.scriptContent && !deployForm.value.file) {
    ElMessage.warning(t('deploy.pleaseSelectFile'))
    return
  }

  deploying.value = true
  const formData = new FormData()

  if (deployForm.value.file) {
    formData.append('file', deployForm.value.file)
  }

  formData.append('target_path', configForm.value.target_path)
  formData.append('start_cmd', configForm.value.start_cmd)
  formData.append('stop_cmd', configForm.value.stop_cmd)
  formData.append('health_check_url', configForm.value.health_check_url)

  if (type === 'script') {
    formData.append('script_content', deployForm.value.scriptContent)
  }

  try {
    const apiMap = { jar: deployApi.deployJar, static: deployApi.deployStatic, binary: deployApi.deployBinary, docker: deployApi.deployDocker, script: deployApi.deployScript }
    const res = await apiMap[type](formData)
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
      if (logContainer.value) {
        logContainer.value.scrollTop = logContainer.value.scrollHeight
      }
      if (log.message.includes('completed successfully')) {
        deployStatus.value = 'success'
        loadHistory()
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

const loadConfigs = async () => {
  try {
    configs.value = await deployConfigApi.list() || []
  } catch (e) {}
}

const loadHistory = async () => {
  try {
    deployHistory.value = await deployApi.history() || []
  } catch (e) {}
}

const selectConfig = (config) => {
  selectedConfig.value = config
  editingConfig.value = config
  showDeployForm.value = true
  configForm.value = {
    name: config.name,
    type: config.type,
    target_path: config.target_path,
    start_cmd: config.start_cmd,
    stop_cmd: config.stop_cmd,
    health_check_url: config.health_check_url
  }
  deployForm.value = { file: null, scriptContent: '' }
}

const showAddConfig = () => {
  editingConfig.value = null
  selectedConfig.value = null
  showDeployForm.value = true
  configForm.value = { name: '', type: 'jar', target_path: '', start_cmd: '', stop_cmd: '', health_check_url: '' }
  deployForm.value = { file: null, scriptContent: '' }
}

const cancelConfig = () => {
  showDeployForm.value = false
  editingConfig.value = null
  selectedConfig.value = null
}

const saveConfig = async () => {
  if (!configForm.value.name) {
    ElMessage.warning(t('deploy.configNamePlaceholder'))
    return
  }
  try {
    if (editingConfig.value) {
      await deployConfigApi.update(editingConfig.value.id, configForm.value)
    } else {
      await deployConfigApi.create(configForm.value)
    }
    showDeployForm.value = false
    loadConfigs()
    ElMessage.success(t('common.success'))
  } catch (e) {
    ElMessage.error(t('common.error'))
  }
}

const deleteConfig = async (config) => {
  try {
    await ElMessageBox.confirm(t('deploy.confirmDeleteConfig'), t('common.confirm'), { type: 'warning' })
    await deployConfigApi.delete(config.id)
    if (selectedConfig.value?.id === config.id) {
      cancelConfig()
    }
    loadConfigs()
    ElMessage.success(t('common.success'))
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(t('common.error'))
    }
  }
}

const viewHistoryLogs = async (row) => {
  try {
    historyLogs.value = await deployApi.historyLogs(row.id) || []
    showLogsDialog.value = true
  } catch (e) {}
}

const handleRollback = async (id) => {
  try {
    await ElMessageBox.confirm(t('dashboard.confirmRollback'), t('common.confirm'), { type: 'warning' })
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
  loadConfigs()
  loadHistory()
})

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

.config-list {
  max-height: 500px;
  overflow-y: auto;
}

.config-item {
  padding: 12px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.config-item:hover {
  border-color: #409eff;
}

.config-item.active {
  border-color: #409eff;
  background-color: #ecf5ff;
}

.config-name {
  font-weight: 500;
  margin-bottom: 4px;
}

.config-type {
  margin-bottom: 4px;
}

.config-actions {
  display: flex;
  justify-content: flex-end;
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
