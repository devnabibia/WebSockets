(() => {
  const $ = (id) => document.getElementById(id);
  const statusDot = $("statusDot"), statusText = $("statusText");
  const joinPanel = $("joinPanel"), joinForm = $("joinForm"), nameInput = $("nameInput");
  const chatPanel = $("chatPanel"), onlineCount = $("onlineCount"), messages = $("messages");
  const form = $("messageForm"), input = $("messageInput"), sendButton = $("sendButton");
  const changeNameButton = $("changeNameButton");
  let socket, reconnectTimer, reconnectDelay = 1000, manuallyClosed = false;
  let displayName = "", clientId = 0, hasMessages = false;

  function setStatus(state, label) {
    statusDot.className = "dot " + state;
    statusText.textContent = label;
    sendButton.disabled = state !== "online";
  }
  function connect() {
    if (manuallyClosed || !displayName) return;
    const scheme = location.protocol === "https:" ? "wss:" : "ws:";
    socket = new WebSocket(scheme + "//" + location.host + "/ws?name=" + encodeURIComponent(displayName));
    setStatus("", "Connecting…");
    socket.addEventListener("open", () => {
      reconnectDelay = 1000; setStatus("online", "Connected"); input.focus();
    });
    socket.addEventListener("message", (event) => {
      if (typeof event.data !== "string") return;
      let data; try { data = JSON.parse(event.data); } catch { return; }
      if (data.type === "welcome") { clientId = data.clientId; updateOnline(data.online); }
      else if (data.type === "presence") updateOnline(data.online);
      else if (data.type === "message") appendMessage(data);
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
  function updateOnline(count) {
    onlineCount.textContent = String(Number.isFinite(count) ? count : 0);
  }
  function appendMessage(data) {
    if (!hasMessages) { messages.replaceChildren(); hasMessages = true; }
    const item = document.createElement("article");
    item.className = "message" + (data.clientId === clientId ? " mine" : "");
    const author = document.createElement("strong");
    author.className = "message-author"; author.textContent = data.name || "Guest";
    const content = document.createElement("div");
    content.className = "message-text"; content.textContent = data.text || "";
    const time = document.createElement("time");
    const date = new Date(data.timestamp || Date.now());
    time.dateTime = date.toISOString();
    time.textContent = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit" }).format(date);
    item.append(author, content, time); messages.appendChild(item);
    messages.scrollTop = messages.scrollHeight;
  }
  joinForm.addEventListener("submit", (event) => {
    event.preventDefault();
    displayName = nameInput.value.trim().replace(/\s+/g, " ").slice(0, 24);
    if (!displayName) { nameInput.focus(); return; }
    localStorage.setItem("websocket-chat-name", displayName);
    joinPanel.hidden = true; chatPanel.hidden = false; connect();
  });
  changeNameButton.addEventListener("click", () => {
    manuallyClosed = true; clearTimeout(reconnectTimer); socket?.close();
    displayName = ""; clientId = 0; hasMessages = false; messages.replaceChildren();
    const empty = document.createElement("div"); empty.className = "empty";
    const icon = document.createElement("div"); icon.className = "empty-icon"; icon.textContent = "↗";
    const title = document.createElement("strong"); title.textContent = "No messages yet";
    const description = document.createElement("span"); description.textContent = "Send the first message to start the conversation.";
    empty.append(icon, title, description); messages.appendChild(empty);
    chatPanel.hidden = true; joinPanel.hidden = false;
    nameInput.value = localStorage.getItem("websocket-chat-name") || "";
    setStatus("", "Not connected"); sendButton.disabled = true; manuallyClosed = false; nameInput.focus();
  });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const value = input.value.trim();
    if (!value || !socket || socket.readyState !== WebSocket.OPEN) return;
    socket.send(value); input.value = ""; input.focus();
  });
  window.addEventListener("beforeunload", () => {
    manuallyClosed = true; clearTimeout(reconnectTimer); socket?.close();
  });
  nameInput.value = localStorage.getItem("websocket-chat-name") || "";
})();
