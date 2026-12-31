if (navigator.clipboard) {
  for (const block of document.querySelectorAll('pre > code')) {
    const button = document.createElement('button')
    button.className = 'copy-code'
    button.textContent = 'Copy'
    button.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(block.textContent)
        button.textContent = 'Copied'
      } catch {
        const range = document.createRange()
        range.selectNodeContents(block)
        window.getSelection().removeAllRanges()
        window.getSelection().addRange(range)
        button.textContent = 'Selected'
      }
      setTimeout(() => { button.textContent = 'Copy' }, 1800)
    })
    block.parentElement.prepend(button)
  }
}
