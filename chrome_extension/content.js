
function getFocusedEditable() {
  const el = document.activeElement

  if (!el || !(el instanceof HTMLElement)) return null

  if (el instanceof HTMLTextAreaElement) {
    return !el.disabled && !el.readOnly ? el : null
  }

  if (el instanceof HTMLInputElement) {
    const supportedTypes = [
      "text",
      "search",
      "url",
      "tel",
      "email",
      "password"
    ]

    return supportedTypes.includes(el.type) &&
      !el.disabled &&
      !el.readOnly
      ? el
      : null
  }

  if (el.isContentEditable) return el

  return null
}

function insertText(el, text) {
  if (
    el instanceof HTMLInputElement ||
    el instanceof HTMLTextAreaElement
  ) {
    const start = el.selectionStart ?? el.value.length
    const end = el.selectionEnd ?? start

    const value = el.value
    const newValue =
      value.slice(0, start) + text + value.slice(end)

    // Используем нативный setter, в том числе для React-controlled inputs.
    const prototype = el instanceof HTMLInputElement
      ? HTMLInputElement.prototype
      : HTMLTextAreaElement.prototype

    const setter = Object.getOwnPropertyDescriptor(
      prototype,
      "value"
    ).set

    setter.call(el, newValue)

    el.setSelectionRange(
      start + text.length,
      start + text.length
    )

    el.dispatchEvent(new InputEvent("input", {
      bubbles: true,
      inputType: "insertText",
      data: text
    }))

    return true
  }

  if (el.isContentEditable) {
    return document.execCommand("insertText", false, text)
  }

  return false
}

async function copyText(text) {
  await navigator.clipboard.writeText(text)
}

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (
    message?.type !== "LITL_HANDLE_RESULT" &&
    message?.type !== "LITL_COPY_ONLY"
  ) {
    return
  }

  (async () => {
    const text = message.text

    if (typeof text !== "string" || !text) {
      return { status: "error" }
    }

    // Принудительное копирование, без попытки вставки.
    if (message.type === "LITL_COPY_ONLY") {
      await copyText(text)
      return { status: "copied" }
    }

    const el = getFocusedEditable()

    if (el && insertText(el, text)) {
      return { status: "inserted" }
    }

    await copyText(text)
    return { status: "copied" }
  })()
    .then(sendResponse)
    .catch(error => {
      console.error("LITL: ошибка обработки результата:", error)

      sendResponse({
        status: "error",
        error: String(error)
      })
    })

  return true
})

