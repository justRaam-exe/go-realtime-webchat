const params = new URLSearchParams(window.location.search);
const room = params.get("room");

if (!room) {
    alert("No room specified. Ridirecting to home page...");
    window.location.href = "/";
}

const socket = new WebSocket(`ws://${location.host}/room?room=${room}`);

socket.onmessage = (event) => {
    try {
        const data = JSON.parse(event.data);

        // create message container div
        const messageContainer = document.createElement("div");
        messageContainer.classList.add("message-container");

        // create username div
        const usernameDiv = document.createElement("div");
        usernameDiv.classList.add("username");
        usernameDiv.textContent = data.name;

        // create message text div
        const messageDiv = document.createElement("div");
        messageDiv.classList.add("message");
        messageDiv.textContent = data.message;

        messageContainer.appendChild(usernameDiv);
        messageContainer.appendChild(messageDiv);

        document.getElementById("messages").appendChild(messageContainer);

        // auto scroll messages div
        const messagesDivScroll = document.getElementById("messages");
        messagesDivScroll.scrollTop = messagesDivScroll.scrollHeight;

    } catch (err) {
        console.error("Invalid JSON receiver:", event.data);
    }
};

function sendMessage() {
    const inputMsg = document.getElementById("msg");
    if (inputMsg.value.trim() !== "") {
        socket.send(inputMsg.value);
        inputMsg.value = "";
    }
}

document.getElementById("sendBtn").addEventListener("click", sendMessage);

document.getElementById("msg").addEventListener("keyup", function (event) {
    if (event.key === "Enter") {
        sendMessage();
    }
});