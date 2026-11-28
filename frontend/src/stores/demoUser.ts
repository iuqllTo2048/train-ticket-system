import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useDemoUser = defineStore('demo-user', () => {
  const userId = ref(localStorage.getItem('xingyuan-demo-user')?.trim() || 'U001')
  function setUserId(value: string) {
    const next = value.trim()
    if (!next || Array.from(next).length > 64) return false
    userId.value = next
    localStorage.setItem('xingyuan-demo-user', next)
    return true
  }
  return { userId, setUserId }
})
