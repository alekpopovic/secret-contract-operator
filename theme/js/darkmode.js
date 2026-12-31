// MkDocs' bundled switcher assumes that highlight.js stylesheets exist.
(() => {
  const system = matchMedia('(prefers-color-scheme: dark)')
  const buttons = document.querySelectorAll('[data-bs-theme-value]')
  const key = 'sco-theme'
  let mode = localStorage.getItem(key) || 'dark'

  function apply() {
    document.documentElement.dataset.bsTheme =
      mode === 'auto' ? (system.matches ? 'dark' : 'light') : mode
    for (const button of buttons) {
      const active = button.dataset.bsThemeValue === mode
      button.setAttribute('aria-pressed', String(active))
      button.querySelector('.fa-check').classList.toggle('d-none', !active)
      if (active) document.querySelector('#theme-menu i').className = button.querySelector('i').className
    }
  }

  for (const button of buttons) {
    button.addEventListener('click', () => {
      mode = button.dataset.bsThemeValue
      localStorage.setItem(key, mode)
      apply()
    })
  }
  system.addEventListener('change', apply)
  apply()
})()
