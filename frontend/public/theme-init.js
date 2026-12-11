// Apply the saved theme before first paint (same key/values as useColorMode).
try {
  var m = localStorage.getItem('vueuse-color-scheme') || 'auto'
  if (m === 'dark' || (m === 'auto' && matchMedia('(prefers-color-scheme: dark)').matches))
    document.documentElement.classList.add('dark')
} catch (e) {}
