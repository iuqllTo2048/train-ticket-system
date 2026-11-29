<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { ChevronDown, Menu, TrainFront, UserRound } from 'lucide-vue-next'
import { useDemoUser } from '../stores/demoUser'

const user = useDemoUser()
const dialog = ref<HTMLDialogElement>()
const userInput = ref<HTMLInputElement>()
const draft = ref('')
const formError = ref('')
const navOpen = ref(false)

function openUser() {
  draft.value = user.userId
  formError.value = ''
  dialog.value?.showModal()
  void nextTick(() => userInput.value?.select())
}
function saveUser() {
  if (!user.setUserId(draft.value)) { formError.value = '请输入 1–64 个字符的演示用户 ID。'; return }
  dialog.value?.close()
}
</script>

<template>
  <a class="skip-link" href="#main-content">跳转到主要内容</a>
  <header class="topbar">
    <div class="container topbar-inner">
      <RouterLink class="brand" to="/" aria-label="行远铁路首页" @click="navOpen = false">
        <span class="brand-mark"><TrainFront :size="25" :stroke-width="1.9" /></span>
        <span><strong>行远铁路</strong><small>RAILWAY SERVICE</small></span>
      </RouterLink>
      <button class="icon-button nav-toggle" type="button" aria-controls="primary-nav" :aria-expanded="navOpen"
        aria-label="打开导航" @click="navOpen = !navOpen"><Menu :size="23" /></button>
      <nav id="primary-nav" aria-label="主导航" :class="{ 'nav-open': navOpen }">
        <RouterLink :class="{ current: ['home', 'trains', 'booking'].includes(String($route.name)) }" to="/" @click="navOpen = false">车票预订</RouterLink>
        <RouterLink :class="{ current: ['orders', 'order'].includes(String($route.name)) }" to="/orders" @click="navOpen = false">我的订单</RouterLink>
        <RouterLink :class="{ current: $route.name === 'lab' }" to="/lab" @click="navOpen = false">数据化可视化平台</RouterLink>
        <RouterLink :class="{ current: $route.name === 'admin' }" to="/admin/trains" @click="navOpen = false">车次管理</RouterLink>
      </nav>
      <button class="user-trigger" type="button" aria-haspopup="dialog" @click="openUser">
        <UserRound :size="17" /><span><small>演示用户</small><strong>{{ user.userId }}</strong></span><ChevronDown :size="15" />
      </button>
    </div>
  </header>

  <main id="main-content" tabindex="-1"><slot /></main>

  <footer class="site-footer">
    <div class="container footer-inner">
      <RouterLink class="brand footer-brand" to="/"><TrainFront :size="20" /><strong>行远铁路</strong><small>RAILWAY SERVICE</small></RouterLink>
      <p>大学数据结构课程设计演示系统 · 仅供教学使用</p>
    </div>
  </footer>

  <dialog ref="dialog" class="dialog" aria-labelledby="demo-user-title">
    <form @submit.prevent="saveUser">
      <h2 id="demo-user-title">设置演示用户</h2>
      <p class="muted">用户 ID 用于关联订单，保存在当前浏览器。</p>
      <label class="field">演示用户 ID<input ref="userInput" v-model="draft" required maxlength="64" autocomplete="off" /></label>
      <p v-if="formError" class="text-error" role="alert">{{ formError }}</p>
      <div class="dialog-actions">
        <button type="button" class="button secondary" @click="dialog?.close()">取消</button>
        <button type="submit" class="button primary">保存</button>
      </div>
    </form>
  </dialog>
</template>
