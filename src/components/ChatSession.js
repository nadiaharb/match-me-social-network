import React, { useState, useEffect, useContext, useRef, useCallback } from 'react';
import '../css/app.css';
import { useParams } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import axios from "../axiosConfig";

const MAX_RETRY_ATTEMPTS = 5;
const RETRY_DELAY = 3000; // 3 seconds

const ChatSession = () => {
    const { sessionId, connectedUserId } = useParams();
    const { authState } = useContext(AuthContext);
    const [messages, setMessages] = useState([]);
    const [newMessage, setNewMessage] = useState('');
    const [isTyping, setIsTyping] = useState(false);
    const [typingUsers, setTypingUsers] = useState([]);

    const [wsConnected, setWsConnected] = useState(false); // New state for WebSocket connection

    const typingTimeoutRef = useRef(null);
    const [userNames, setUserNames] = useState(() => {
        const savedUserNames = localStorage.getItem('userNames');
        return savedUserNames ? JSON.parse(savedUserNames) : {};
    });


    const [currentPage, setCurrentPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [totalCount, setTotalCount] = useState(0);

    const socketRef = useRef(null);
    const messageContainerRef = useRef(null);
    const userNamesRef = useRef(userNames);

    const handleScroll = () => {
        const container = messageContainerRef.current;
        if (container.scrollTop === 0 && currentPage < totalPages) {
            fetchMessages(currentPage + 1);
        }
    };

    useEffect(() => {
        userNamesRef.current = userNames;
    }, [userNames]);


    useEffect(() => {
        const container = messageContainerRef.current;
        container.addEventListener('scroll', handleScroll);
        return () => container.removeEventListener('scroll', handleScroll);
    }, [currentPage, totalPages]);

    const fetchUserNames = async (userIds) => {
        const uniqueUserIds = Array.from(new Set(userIds));
        const unknownUserIds = uniqueUserIds.filter(id => !userNamesRef.current[id]);

        if (unknownUserIds.length > 0) {
            try {
                const userRequests = unknownUserIds.map(id =>
                    axios.get(`/api/users/${id}`).catch(error => {
                        console.error(`Error fetching user ${id}:`, error);
                        return null;
                    })
                );

                const userResponses = await Promise.all(userRequests);

                const newUserNames = userResponses.reduce((acc, response) => {
                    if (response && response.data) {
                        acc[response.data.id] = response.data.name;
                    }
                    return acc;
                }, {});

                setUserNames(prevUserNames => {
                    const updatedUserNames = { ...prevUserNames, ...newUserNames };
                    localStorage.setItem('userNames', JSON.stringify(updatedUserNames));
                    return updatedUserNames;
                });
            } catch (error) {
                console.error('Error fetching user names:', error);
            }
        }
    };


    const fetchMessages = useCallback(async (page = 1) => {
        try {
            console.log("Trying to fetch messages.")
            const response = await axios.get(`/api/chat/sessions/${sessionId}/messages?page=${page}&pageSize=20`);
            if (response.data && Array.isArray(response.data.messages)) {
                // Iterate through each message to log its fields
                response.data.messages.forEach((message, index) => {
                    console.log(`Message ${index}:`);
                    Object.entries(message).forEach(([key, value]) => {
                        console.log(`  ${key}: ${value}`);
                    });
                });
                const newMessages = response.data.messages.reverse();
                console.log("New messages array:", newMessages);

                setMessages(prevMessages => {
                    const updatedMessages = [...newMessages, ...prevMessages];
                    // Remove duplicates based on message ID
                    return Array.from(new Map(updatedMessages.map(item => [item.id, item])).values());
                });
                setTotalPages(response.data.totalPages);
                setCurrentPage(response.data.currentPage);
                setTotalCount(response.data.totalCount);

                const userIds = newMessages.flatMap(msg => [msg.sender_id, msg.receiver_id]);

                console.log("User IDs to fetch:", userIds);

                fetchUserNames(userIds);
            } else {
                console.warn("No messages found for this session");
            }
        } catch (error) {
            console.error('Error fetching messages:', error);
        }
    }, [sessionId]);
    useEffect(() => {
        fetchMessages();
    }, [fetchMessages]);

    useEffect(() => {
        const wsProtocol = GO_SERVER.startsWith('https') ? 'wss:' : 'ws:';
        const wsUrl = `${wsProtocol}//${GO_SERVER.replace(/^https?:\/\//, '')}/ws/chat/${sessionId}?token=${document.cookie}`;
        console.log(`Connecting to WebSocket URL: ${wsUrl}`); // Add logging

        socketRef.current = new WebSocket(wsUrl);

        socketRef.current.onopen = () => {
            console.log('WebSocket connection established');
            setWsConnected(true); // Set WebSocket connected state to true 
            console.log("Ws connected")
        };

        socketRef.current.onmessage = (event) => {
            console.log('WebSocket message received:', event.data);
            const message = JSON.parse(event.data);
            console.log(`Msg content: ${message.content}`);
            if (message.type === 'chat') {
                console.log('New chat message:', message);
                setMessages(prevMessages => [...prevMessages, message]);
                const userIds = [message.senderId, message.receiverId];
                fetchUserNames(userIds);
            } else if (message.type === 'typing') {
                handleTypingIndicator(message);
            }
        };

        socketRef.current.onclose = () => {
            console.log('WebSocket connection closed');
            console.log("Ws disconnected")
            setWsConnected(false); // Set WebSocket connected state to false
        };

        socketRef.current.onerror = (error) => {
            console.error('WebSocket error', error);
            console.log("Ws disconnected")
            setWsConnected(false); // Set WebSocket connected state to false
        };

        return () => {
            if (socketRef.current) {
                socketRef.current.close();
            }
        };
    }, [sessionId]);

    const sendMessage = async () => {
        try {
            const message = {
                type: "chat",
                content: newMessage,
                senderId: authState.userID,
                receiverId: parseInt(connectedUserId, 10),
                sessionId: parseInt(sessionId, 10)
            };

            socketRef.current.send(JSON.stringify(message));
            setNewMessage('');
        } catch (error) {
            console.error('Error sending message:', error);
        }
    };

    const handleTyping = () => {
        if (isTyping && wsConnected) {
            setIsTyping(true);
            socketRef.current.send(JSON.stringify({
                type: "typing",
                sessionId: parseInt(sessionId, 10),
                userId: authState.userID,
                isTyping: true
            }));
        }
        // Use clearTimeout to cancel the previous timeout
        if (typingTimeoutRef.current) {
            clearTimeout(typingTimeoutRef.current);
        }
        typingTimeoutRef.current = setTimeout(() => {
            setIsTyping(false);
            if (wsConnected) {
                socketRef.current.send(JSON.stringify({
                    type: "typing",
                    sessionId: parseInt(sessionId, 10),
                    userId: authState.userID,
                    isTyping: false
                }));
            }
        }, 2000);
    };

    const handleTypingIndicator = useCallback((typingMessage) => {
        setTypingUsers((prevTypingUsers) => {
            const newTypingUsers = new Set(prevTypingUsers);
            if (typingMessage.isTyping) {
                newTypingUsers.add(typingMessage.userId);
            } else {
                newTypingUsers.delete(typingMessage.userId);
            }
            return newTypingUsers;
        });
    }, []);

    const TypingIndicator = () => {
        const typingUsersArray = Array.from(typingUsers);
        if (typingUsersArray.length === 0) {
            console.log("No typing users")
            return null;
        }

        if (typingUsersArray.length === 1) {
            const typingUser = userNames[typingUsersArray[0]] || typingUsersArray[0];
            return <p>{typingUser} is typing...</p>;
        } else if (typingUsersArray.length === 2) {
            const user1 = userNames[typingUsersArray[0]] || typingUsersArray[0];
            const user2 = userNames[typingUsersArray[1]] || typingUsersArray[1];
            return <p>{user1} and {user2} are typing...</p>;
        } else {
            return <p>Multiple people are typing...</p>;
        }
    };

    return (
        <div>
            <h1>Chat Session</h1>
            <div ref={messageContainerRef} className="message-container" style={{ height: '400px', overflowY: 'auto' }}>
                {messages.map((message, index) => (
                    <div key={`${message.id || 'Key not found'}-${message.timestamp}-${index}`} className={`message ${message.senderId === authState.userID ? 'sent' : 'received'}`}>
                        <span className="user-id">{userNames[message.senderId] || message.senderName}: </span>
                        <span className="message-content">{message.content || message.message}</span>
                        <span className="timestamp">{new Date(message.timestamp).toLocaleString()}</span>
                    </div>
                ))}
            </div>
            <div className="typing-indicator">
                {typingUsers.map((userId) => (
                    <p key={userId}>{userNames[userId] || userId} is typing...</p>
                ))}
            </div>
            <div className="message-input">
                <TypingIndicator />
                <input
                    type="text"
                    value={newMessage}
                    onChange={(e) => setNewMessage(e.target.value)}
                    onKeyDown={handleTyping}
                    placeholder="Type a message..."
                    disabled={!wsConnected} // Disable the input if WebSocket is not connected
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