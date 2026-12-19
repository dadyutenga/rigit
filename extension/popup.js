const statusEl = document.getElementById('status')

async function loadTab() {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true })
  document.getElementById('title').value = tab?.title || ''
  document.getElementById('url').value = tab?.url || ''
}

document.getElementById('save').addEventListener('click', async () => {
  const { baseUrl, token } = await chrome.storage.sync.get(['baseUrl', 'token'])
  if (!baseUrl || !token) {
    statusEl.textContent = 'Set the RigIT URL and token in extension options.'
    return
  }

  const response = await fetch(`${baseUrl.replace(/\/$/, '')}/api/v1/knowledge`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({
      type: document.getElementById('type').value,
      title: document.getElementById('title').value,
      source_url: document.getElementById('url').value,
      content: document.getElementById('content').value,
    }),
  })

  const payload = await response.json()
  statusEl.textContent = response.ok ? 'Saved to RigIT.' : payload.error?.message || 'Could not save.'
})

void loadTab()
