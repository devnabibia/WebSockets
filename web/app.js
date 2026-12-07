(() => {
  const statusDot = document.getElementById("statusDot");
  const statusText = document.getElementById("statusText");
  const messages = document.getElementById("messages");
  const emptyState = document.getElementById("emptyState");
  const form = document.getElementById("messageForm");
  const input = document.getElementById("messageInput");
  const sendButton = document.getElementById("sendButton");
  let socket;
  let reconnectTimer;
  let reconnectDelay = 1000;
  let manuallyClosed = false;

  function setStatus(state, label) {
    statusDot.className = "dot " + state;
    statusText.textContent = label;
    sendButton.disabled = state !== "online";
  }

  function connect() {
    if (manuallyClosed) return;
    const scheme = location.protocol === "https:" ? "wss:" : "ws:";
    socket = new WebSocket(scheme + "//" + location.host + "/ws");
    setStatus("", "Connecting…");

    socket.addEventListener("open", () => {
      reconnectDelay = 1000;
      setStatus("online", "Connected");
    });
    socket.addEventListener("message", (event) => {
      if (typeof event.data !== "string") return;
      appendMessage(event.data);
    });
    socket.addEventListener("close", () => {
      setStatus("offline", "Reconnecting…");
      if (!manuallyClosed) {
        clearTimeout(reconnectTimer);
        reconnectTimer = setTimeout(connect, reconnectDelay);
        reconnectDelay = Math.min(reconnectDelay * 2, 15000);
      }
    });
    socket.addEventListener("error", () => setStatus("offline", "Connection issue"));
  }

  function appendMessage(value) {
    emptyState?.remove();
    const item = document.createElement("article");
    item.className = "message";
    const content = document.createElement("div");
    content.textContent = value;
    const time = document.createElement("time");
    time.dateTime = new Date().toISOString();
    time.textContent = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit" }).format(new Date());
    item.append(content, time);
    messages.appendChild(item);
    messages.scrollTop = messages.scrollHeight;
  }

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const value = input.value.trim();
    if (!value || !socket || socket.readyState !== WebSocket.OPEN) return;
    socket.send(value);
    // The server broadcasts the message back to every connected client,
    // including this sender. Render it only when that broadcast arrives.
    input.value = "";
    input.focus();
  });

  window.addEventListener("beforeunload", () => {
    manuallyClosed = true;
    clearTimeout(reconnectTimer);
    socket?.close();
  });

  connect();
})();
