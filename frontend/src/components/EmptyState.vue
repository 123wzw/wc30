<template>
  <div class="empty-state">
    <div class="empty-content">
      <div class="icon-wrapper">
        <el-icon :size="80" color="#3b82f6"><Monitor /></el-icon>
      </div>
      <h2>选择或创建一个直播流</h2>
      <p>从左侧列表选择一个流查看详情，或创建新的流媒体转发任务</p>
      <div class="feature-grid">
        <div class="feature">
          <el-icon :size="24" color="#10b981"><VideoPlay /></el-icon>
          <h4>RTMP 输入</h4>
          <span>支持标准 RTMP 流接入</span>
        </div>
        <div class="feature">
          <el-icon :size="24" color="#f59e0b"><Files /></el-icon>
          <h4>HLS 转码</h4>
          <span>实时转码为 HLS 切片</span>
        </div>
        <div class="feature">
          <el-icon :size="24" color="#8b5cf6"><Share /></el-icon>
          <h4>多路分发</h4>
          <span>RTMP / SRT 多平台输出</span>
        </div>
        <div class="feature">
          <el-icon :size="24" color="#ec4899"><DataAnalysis /></el-icon>
          <h4>实时监控</h4>
          <span>带宽帧率可视化</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
</script>

<style scoped>
.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  min-height: 500px;
}

.empty-content {
  text-align: center;
  max-width: 560px;
}

.icon-wrapper {
  width: 140px;
  height: 140px;
  margin: 0 auto 24px;
  border-radius: 50%;
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.2) 0%, rgba(139, 92, 246, 0.2) 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  border: 2px solid rgba(59, 130, 246, 0.3);
}

.empty-content h2 {
  font-size: 24px;
  font-weight: 700;
  color: #f1f5f9;
  margin: 0 0 12px 0;
}

.empty-content p {
  font-size: 15px;
  color: #94a3b8;
  margin: 0 0 36px 0;
  line-height: 1.6;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.feature {
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 12px;
  padding: 20px;
  text-align: left;
  transition: all 0.2s;
}

.feature:hover {
  border-color: #475569;
  transform: translateY(-2px);
}

.feature h4 {
  font-size: 14px;
  font-weight: 600;
  color: #e2e8f0;
  margin: 10px 0 4px 0;
}

.feature span {
  font-size: 12px;
  color: #94a3b8;
}
</style>
