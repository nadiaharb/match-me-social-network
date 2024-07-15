import React, { useState, useEffect, useContext } from 'react';
import '../css/app.css';
import { useNavigate, Link, useParams } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import axios from "../axiosConfig";

const ChatSession = () => {
    const { authState } = useContext(AuthContext);
    const { sessionId } = useParams();
    const [messages, setMessages] = useState([]);
    const [newMessage, setNewMessage] = useState('');

    useEffect(() => {
        const startChat = async (connectedUserID) => {
            try {
                const response = await axios.post(`/api/chat/sessions/init`, {
                    user1ID: authState.userID,
                    user2ID: connectedUserID
                });
                if (response.data && response.data.sessionId) {
                    navigate(`/chat/${response.data.sessionId}`);
                } else {
                    console.error('Failed to create chat session');
                }
            } catch (error) {
                console.error('Error starting chat:', error);
            }
        };

        startChat();
        // You might want to set up a websocket connection here for real-time updates
    }, [sessionId]);

    const sendMessage = async () => {
        try {
            await axios.post(`${GO_SERVER}/api/chat/sessions/${sessionId}/messages`, {
                senderId: authState.userID,
                content: newMessage
            });
            setNewMessage('');
            // Optionally, fetch messages again or update the local state
        } catch (error) {
            console.error('Error sending message:', error);
        }
    };

    return (
        <div>
            <h1>Chat Session</h1>
            <div className="message-container">
                {messages.map((message) => (
                    <div key={message.id} className={`message ${message.senderId === authState.userID ? 'sent' : 'received'}`}>
                        {message.content}
                    </div>
                ))}
            </div>
            <div className="message-input">
                <input
                    type="text"
                    value={newMessage}
                    onChange={(e) => setNewMessage(e.target.value)}
                    placeholder="Type a message..."
                />
                <button onClick={sendMessage}>Send</button>
            </div>
        </div>
    );
};

export default ChatSession;

/*
Implementation notes base

Initiating a Chat Session:

User clicks "Start Chat" with another user.
Frontend makes an HTTP request to create a chat session.
Backend creates a new chat session in the database and returns a session ID.


Connecting to WebSocket:

Frontend initiates a WebSocket connection to a URL like:
ws://server/ws/chat/{sessionId}?token={JWT}
The JWT is included as a query parameter for authentication.


WebSocket Handshake:

Backend receives the WebSocket connection request.
It extracts the JWT from the URL and validates it.
If valid, it upgrades the connection to a WebSocket.


Managing WebSocket Connections:

Backend maintains a map of active WebSocket connections, keyed by user ID and/or session ID.
When a user connects, their connection is added to this map.


Sending Messages:

User types a message and hits send.
Frontend sends the message through the WebSocket connection.
Message format might be: {type: "message", content: "Hello", sessionId: "123"}


Receiving Messages on Backend:

Backend receives the WebSocket message.
It validates the sender's permissions for the given chat session.
The message is then saved to the database.


Broadcasting Messages:

Backend looks up all active connections for the chat session.
It sends the message to all relevant connected clients via their WebSocket connections.


Receiving Messages on Frontend:

Other connected clients receive the message through their WebSocket connections.
Frontend updates the UI to display the new message.


Handling Disconnections:

If a WebSocket connection closes, the backend removes it from the active connections map.
Users can reconnect by establishing a new WebSocket connection with their JWT.


Fetching Message History:

When a user opens a chat session, the frontend makes an HTTP request to fetch recent message history.
This ensures users can see messages sent while they were offline.


Presence and Typing Indicators:

WebSocket can be used to send/receive real-time updates about user status (online/offline) and typing indicators.


Error Handling and Reconnection:

Frontend monitors the WebSocket connection and attempts to reconnect if it drops.
Backend handles scenarios where messages can't be delivered immediately (e.g., user is offline).


Scaling Considerations:

For larger systems, you might use a pub/sub system (like Redis) to manage message distribution across multiple server instances.
*/