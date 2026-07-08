import { ref } from 'vue'
export function useToast() {
  const toasts = ref([])
  return { toasts, toast: () => {}, success: () => {}, error: () => {} }
}
export function showToast() {}
