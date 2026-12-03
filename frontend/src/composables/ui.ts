import { useColorMode, useMediaQuery } from '@vueuse/core'
import { ref } from 'vue'

export const isDesktop = useMediaQuery('(min-width: 1024px)')
export const colorMode = useColorMode({ emitAuto: true, disableTransition: false })

export const paletteOpen = ref(false)
export const newClientOpen = ref(false)

export function toggleTheme() {
  colorMode.value = colorMode.state.value === 'dark' ? 'light' : 'dark'
}
