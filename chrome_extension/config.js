export const SITES_CONFIG = [
  {
    name: "Telegram Web K",
    urlPattern: /web\.telegram\.org\/k\//,
    selectors: {
      messageContainer: ".bubble",
      text: ".message",
      author: ".peer-title",
      outgoingSelector: ".is-out",
      limit: 15
    }
  },
  {
    name: "WhatsApp Web",
    urlPattern: /web\.whatsapp\.com/,
    selectors: {
      messageContainer: "div[role='row']",
      text: "span.selectable-text",
      outgoingSelector: ".message-out",
      limit: 10
    }
  }
]
