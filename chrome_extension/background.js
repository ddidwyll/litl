import { SITES_CONFIG } from './config.js'

let sourceTabId = null
let eventSource = null

const ID = crypto.randomUUID()

function connectSSE() {
  if (eventSource) {
    eventSource.close()
  }

  eventSource = new EventSource(`http://localhost:4243/feed?ID=${ID}`)

  eventSource.addEventListener("data", async (event) => {
    const text = event.data
    if (!text) return

    try {
      await handleResult(text)
    } catch (err) {
      console.error("Failed to handle SSE message:", err)
    }
  })

  eventSource.onerror = () => {
    console.warn("SSE disconnected. Reconnection in 3s ...")
    eventSource.close()
    setTimeout(connectSSE, 3000)
  }
}

connectSSE()

function extractDialogFromPage(selectors) {
  let userComment = ""
  const activeEl = document.activeElement
  if (activeEl && (activeEl.tagName === "INPUT" || activeEl.tagName === "TEXTAREA" || activeEl.isContentEditable)) {
    userComment = (activeEl.value || activeEl.innerText || "").trim()
  }

  const allNodes = Array.from(document.querySelectorAll(selectors.messageContainer))
  const nodes = selectors.limit > 0 ? allNodes.slice(-selectors.limit) : allNodes
  const dialog = []

  for (const node of nodes) {
    const textEl = node.querySelector(selectors.text)
    if (!textEl) continue

    const text = textEl.innerText.trim()
    if (!text) continue

    let role = "Interlocutor"
    if (selectors.outgoingSelector && node.matches(selectors.outgoingSelector)) {
      role = "User"
    } else if (selectors.author) {
      const authorEl = node.querySelector(selectors.author)
      if (authorEl && authorEl.innerText.trim()) {
        role = authorEl.innerText.trim()
      }
    }

    dialog.push(`[${role}]: ${text}`)
  }

  return { dialog, userComment }
}

async function handleResult(text) {
  const [tab] = await chrome.tabs.query({
    active: true,
    lastFocusedWindow: true
  })

  let result = null

  // Сначала пробуем обработать результат
  // в текущей активной вкладке.
  if (tab?.id != null) {
    try {
      result = await chrome.tabs.sendMessage(tab.id, {
        type: "LITL_HANDLE_RESULT",
        text
      })
    } catch (err) {
      // Например, на этой странице нет content script.
      console.debug("LITL: content script недоступен", err)
    }
  }

  if (result?.status === "inserted") {
    return
  }

  if (result?.status === "copied") {
    await notifyCopied()
    return
  }

  // Если активная вкладка не поддерживает расширение,
  // копируем через content script исходной вкладки.
  if (sourceTabId != null) {
    try {
      result = await chrome.tabs.sendMessage(sourceTabId, {
        type: "LITL_COPY_ONLY",
        text
      })
    } catch (err) {
      console.error("LITL: не удалось скопировать результат", err)
    }
  }

  if (result?.status === "copied") {
    await notifyCopied()
  } else {
    console.error("LITL: результат не удалось доставить", result)
  }
}

async function notifyCopied() {
  await chrome.notifications.create({
    type: "basic",
    title: "LITL",
    iconUrl: chrome.runtime.getURL("icon.png"),
    message: "Ответ скопирован в буфер обмена. Нажмите Ctrl+V.",
    priority: 2
  })
}

chrome.commands.onCommand.addListener(async (command) => {
  const assistant = command.match(/^trigger-litl-(.+)$/)?.at(1)
  if (!assistant) return

  if (eventSource?.readyState !== EventSource.OPEN) connectSSE()

  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true })
  if (!tab || !tab.url) return
  sourceTabId = tab.id

  const siteConfig = SITES_CONFIG.find(site => site.urlPattern.test(tab.url))
  if (!siteConfig) return

  try {
    const [{ result }] = await chrome.scripting.executeScript({
      target: { tabId: tab.id },
      func: extractDialogFromPage,
      args: [siteConfig.selectors]
    })

    const request = {
      Comment: result.userComment,
      Dialog: result.dialog,
      Assistant: assistant,
      ID
    }

    await fetch("http://localhost:4243/request", {
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
      method: "POST"
    })
  } catch (err) {
    console.error("Ошибка расширения:", err)
  }
})
