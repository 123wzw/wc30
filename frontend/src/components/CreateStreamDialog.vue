<template>
  <el-dialog
    :model-value="visible"
    @update:model-value="$emit('update:visible', $event)"
    title="创建直播流"
    width="640px"
    :close-on-click-modal="false"
    destroy-on-close
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
      <el-form-item label="流名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入流名称，如：主会场直播" />
      </el-form-item>

      <el-form-item label="输入地址" prop="input_url">
        <el-input v-model="form.input_url" placeholder="rtmp://example.com/live/stream" />
        <div class="form-tip">支持 RTMP 协议的推流地址</div>
      </el-form-item>

      <el-form-item label="水印">
        <el-select
          v-model="form.watermark_id"
          placeholder="选择水印（可选）"
          style="width: 100%"
          clearable
        >
          <el-option
            v-for="wm in watermarks"
            :key="wm.id"
            :label="wm.name"
            :value="wm.id"
          >
            <div class="wm-option">
              <img :src="wm.url" class="wm-option-img" />
              <span>{{ wm.name }}</span>
            </div>
          </el-option>
        </el-select>
        <div class="form-tip">选择 PNG 水印会叠加在视频右下角</div>
      </el-form-item>

      <el-divider content-position="left">分发目标</el-divider>

      <div class="targets-list">
        <div
          v-for="(target, index) in form.targets"
          :key="index"
          class="target-card"
        >
          <div class="target-header">
            <span class="target-index">目标 {{ index + 1 }}</span>
            <el-button
              type="danger"
              link
              @click="removeTarget(index)"
              :disabled="form.targets.length === 1"
            >
              <el-icon><Delete /></el-icon>
              删除
            </el-button>
          </div>

          <el-form-item label="名称" :prop="`targets.${index}.name`" :rules="targetRules.name">
            <el-input v-model="target.name" placeholder="如：B站" />
          </el-form-item>

          <el-form-item label="协议" :prop="`targets.${index}.type`" :rules="targetRules.type">
            <el-select v-model="target.type" style="width: 100%">
              <el-option label="RTMP" value="rtmp" />
              <el-option label="SRT" value="srt" />
            </el-select>
          </el-form-item>

          <el-form-item label="地址" :prop="`targets.${index}.url`" :rules="targetRules.url">
            <el-input
              v-model="target.url"
              :placeholder="target.type === 'srt' ? 'srt://host:port?streamid=xxx' : 'rtmp://host/app/key'"
            />
          </el-form-item>
        </div>
      </div>

      <el-button class="add-target-btn" type="primary" plain @click="addTarget">
        <el-icon><Plus /></el-icon>
        添加分发目标
      </el-button>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="loading" @click="onSubmit">创建并启动</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, reactive, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useStreamStore } from '../stores/stream'
import { watermarkAPI } from '../api'

const props = defineProps({
  visible: Boolean
})

const emit = defineEmits(['update:visible', 'created'])

const streamStore = useStreamStore()
const formRef = ref(null)
const loading = ref(false)
const watermarks = ref([])

const form = reactive({
  name: '',
  input_url: '',
  watermark_id: '',
  targets: [
    { name: '', type: 'rtmp', url: '' }
  ]
})

const rules = {
  name: [
    { required: true, message: '请输入流名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度 2-50 字符', trigger: 'blur' }
  ],
  input_url: [
    { required: true, message: '请输入 RTMP 地址', trigger: 'blur' },
    { pattern: /^rtmp(s)?:\/\//i, message: '请输入有效的 RTMP 地址', trigger: 'blur' }
  ]
}

const targetRules = {
  name: [{ required: true, message: '请输入目标名称', trigger: 'blur' }],
  type: [{ required: true, message: '请选择协议类型', trigger: 'change' }],
  url: [{ required: true, message: '请输入目标地址', trigger: 'blur' }]
}

const addTarget = () => {
  form.targets.push({ name: '', type: 'rtmp', url: '' })
}

const removeTarget = (index) => {
  if (form.targets.length > 1) {
    form.targets.splice(index, 1)
  }
}

const resetForm = () => {
  form.name = ''
  form.input_url = ''
  form.watermark_id = ''
  form.targets = [{ name: '', type: 'rtmp', url: '' }]
  formRef.value?.clearValidate()
}

const loadWatermarks = async () => {
  try {
    watermarks.value = await watermarkAPI.list()
  } catch (e) {
    console.error(e)
  }
}

watch(() => props.visible, (val) => {
  if (!val) {
    resetForm()
  } else {
    loadWatermarks()
  }
})

const onSubmit = async () => {
  try {
    await formRef.value.validate()
    loading.value = true

    const created = await streamStore.createStream({
      name: form.name,
      input_url: form.input_url,
      watermark_id: form.watermark_id || '',
      targets: form.targets
    })

    if (created?.id) {
      try {
        await streamStore.startStream(created.id)
        ElMessage.success('流创建成功并已启动')
      } catch (e) {
        ElMessage.warning('流已创建，但启动失败，请手动启动')
      }
      emit('created', created)
      emit('update:visible', false)
    }
  } catch (e) {
    if (e !== false) {
      console.error(e)
      ElMessage.error(e?.message || '创建失败')
    }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.form-tip {
  font-size: 12px;
  color: #64748b;
  margin-top: 4px;
}

.targets-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 12px;
}

.target-card {
  background: #0f172a;
  border: 1px solid #334155;
  border-radius: 10px;
  padding: 14px 16px;
}

.target-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.target-index {
  font-size: 12px;
  font-weight: 600;
  color: #3b82f6;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.add-target-btn {
  width: 100%;
  border-style: dashed !important;
}

.wm-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

.wm-option-img {
  width: 24px;
  height: 24px;
  object-fit: contain;
  background: #0f172a;
  border-radius: 3px;
}
</style>
