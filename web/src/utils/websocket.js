export function createReconnectingWebSocket(url, options = {}) {
  const {
    reconnectInterval = 3000,
    maxReconnectAttempts = 10,
    heartbeatInterval = 30000,
    onMessage = () => {},
    onOpen = () => {},
    onClose = () => {},
    onError = () => {}
  } = options

  let ws = null
  let reconnectAttempts = 0
  let heartbeatTimer = null
  let reconnectTimer = null

  const connect = () => {
    ws = new WebSocket(url)

    ws.onopen = () => {
      reconnectAttempts = 0
      startHeartbeat()
      onOpen()
    }

    ws.onmessage = (event) => {
      if (event.data === 'pong') return
      onMessage(event)
    }

    ws.onclose = () => {
      stopHeartbeat()
      onClose()
      scheduleReconnect()
    }

    ws.onerror = (error) => {
      onError(error)
    }
  }

  const startHeartbeat = () => {
    stopHeartbeat()
    heartbeatTimer = setInterval(() => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send('ping')
      }
    }, heartbeatInterval)
  }

  const stopHeartbeat = () => {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  const scheduleReconnect = () => {
    if (reconnectAttempts >= maxReconnectAttempts) {
      console.warn('Max reconnection attempts reached')
      return
    }

    reconnectTimer = setTimeout(() => {
      reconnectAttempts++
      connect()
    }, reconnectInterval)
  }

  const close = () => {
    stopHeartbeat()
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws) {
      ws.close()
      ws = null
    }
  }

  const send = (data) => {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(data)
    }
  }

  connect()

  return { close, send, getSocket: () => ws }
}
