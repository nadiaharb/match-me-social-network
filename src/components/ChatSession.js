import React, { useState, useEffect, useContext, useRef, useCallback } from 'react';
import '../css/chat.css';
import { useParams } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import axios from "../axiosConfig";

// wsMessages and dbMessages are separate due to time zone processing concerns. It felt more logical to contain dates as UTC and then do any necessary processing on the frontend
// However our ws messages needed separate processing.
const MAX_RETRY_ATTEMPTS = 5;
const RETRY_DELAY = 3000; // 3 seconds

const ChatSession = () => {
    const { sessionId, connectedUserId } = useParams();
    const { authState } = useContext(AuthContext);
    const [dbMessages, setDbMessages] = useState([]);
    const [wsMessages, setWsMessages] = useState([]);
    const [newMessage, setNewMessage] = useState('');
    const [isTyping, setIsTyping] = useState(false);
    const [typingUsers, setTypingUsers] = useState([]);
    const [wsConnected, setWsConnected] = useState(false);


    const [userNames, setUserNames] = useState(() => {
        const savedUserNames = localStorage.getItem('userNames');
        return savedUserNames ? JSON.parse(savedUserNames) : {};
    });

    const [currentPage, setCurrentPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [totalCount, setTotalCount] = useState(0);

    const typingTimeoutRef = useRef(null);
    const socketRef = useRef(null);
    const messageContainerRef = useRef(null);

    const handleScroll = () => {
        const container = messageContainerRef.current;
        if (container.scrollTop === 0 && currentPage < totalPages) {
            fetchMessages(currentPage + 1);
        }
    };

    useEffect(() => {
        const container = messageContainerRef.current;
        container.addEventListener('scroll', handleScroll);
        return () => container.removeEventListener('scroll', handleScroll);
    }, [currentPage, totalPages]);

    const fetchUserNames = useCallback(async (userIds) => {
        const uniqueUserIds = Array.from(new Set(userIds));
        const unknownUserIds = uniqueUserIds.filter(id => !userNames[id]);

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
    }, [userNames]);

    const fetchMessages = useCallback(async (page = 1) => {
        try {
            console.log("Trying to fetch messages.")
            const response = await axios.get(`/api/chat/sessions/${sessionId}/messages?page=${page}&pageSize=20`);
            if (response.data && Array.isArray(response.data.messages)) {
                const newMessages = response.data.messages.reverse();
                console.log("New messages array:", newMessages);

                setDbMessages(prevMessages => {
                    const updatedMessages = [...newMessages, ...prevMessages];
                    return Array.from(new Map(updatedMessages.map(item => [item.id, item])).values());
                });
                setTotalPages(response.data.totalPages);
                setCurrentPage(response.data.currentPage);
                setTotalCount(response.data.totalCount);

                const userIds = newMessages.flatMap(msg => [msg.sender_id, msg.receiver_id]);

                console.log("User IDs to fetch:", userIds);

                await fetchUserNames(userIds);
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
        console.log(`Connecting to WebSocket URL: ${wsUrl}`);

        socketRef.current = new WebSocket(wsUrl);

        socketRef.current.onopen = () => {
            console.log('WebSocket connection established');
            setWsConnected(true);
        };

        socketRef.current.onmessage = async (event) => {
            console.log('WebSocket message received:', event.data);
            const message = JSON.parse(event.data);
            console.log(`Msg content: ${message.content || message.type}`);
            if (message.type === 'chat') {
                console.log('New chat message:', message);
                message.timestamp = new Date(message.timestamp).toLocaleString() // Convert UTC to Local time!
                setWsMessages(prevMessages => [...prevMessages, message]);
                const userIds = [message.senderId, message.receiverId]; // Fetch receiver also just incase.
                await fetchUserNames(userIds);
            } else if (message.type === 'typing') {
                console.log('Handling typing indicators')
                const userIds = [message.senderId]; // Fetch receiver also just incase.
                await fetchUserNames(userIds);
                handleTypingIndicator(message);
            }
        };

        socketRef.current.onclose = () => {
            console.log('WebSocket connection closed');
            setWsConnected(false);
        };

        socketRef.current.onerror = (error) => {
            console.error('WebSocket error', error);
            setWsConnected(false);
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
        if (!isTyping && wsConnected) {
            setIsTyping(true);
            socketRef.current.send(JSON.stringify({
                type: "typing",
                sessionId: parseInt(sessionId, 10),
                senderId: authState.userID,
                isTyping: true
            }));
        }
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
        console.log("Handling typing")
        setTypingUsers((prevTypingUsers) => {
            const newTypingUsers = new Set(prevTypingUsers);
            if (typingMessage.isTyping) {
                console.log("Setting state to isTyping")
                newTypingUsers.add(typingMessage.senderId);
            } else {
                console.log("Deleting isTyping state")
                newTypingUsers.delete(typingMessage.senderId);
            }
            console.log(`Typing users: ${newTypingUsers}`)
            return newTypingUsers;
        });
    }, []);

    useEffect(() => {
        console.log("State of typingUsers:", Array.from(typingUsers));
    }, [typingUsers]);

    const TypingIndicator = () => {
        if (typingUsers.length === 0) {
            console.log("No users typing")
            return null;
        }

        const typingUsersArray = Array.from(typingUsers);
        if (typingUsersArray.length === 1) {
            console.log(Object.keys(typingUsersArray))
            const typingUser = userNames[typingUsersArray[0]] || typingUsersArray[0];
            return <p>{typingUser} is typing...</p>;
        } else if (typingUsersArray.length === 2) {
            const user1 = userNames[typingUsersArray[0]] || typingUsersArray[0];
            const user2 = userNames[typingUsersArray[1]] || typingUsersArray[1];
            return <p>{user1} and {user2} are typing...</p>;
        }
    };


    return (
        <div>
            <h1>Chat Session</h1>
            <div ref={messageContainerRef} className="message-container" style={{ height: '400px', overflowY: 'auto' }}>
                {dbMessages.map((message, index) => (
                    <div key={`${message.id || 'Key not found'}-${message.timestamp}-${index}`} className={`message ${message.senderId === authState.userID ? 'sent' : 'received'}`}>
                        <span className="user-id">{userNames[message.senderId] || message.senderName}: </span>
                        <span className="message-content">{message.content || message.message}</span>
                        <span className="timestamp">
                            {new Date(message.timestamp).toLocaleString(undefined, {
                                timeZone: 'UTC', // Assuming UTC
                            })}
                        </span>
                    </div>
                ))}
                {wsMessages.map((message, index) => (
                    <div key={`${message.id || 'Key not found'}-${message.timestamp}-${index}`} className={`message ${message.senderId === authState.userID ? 'sent' : 'received'}`}>
                        <span className="user-id">{userNames[message.senderId] || message.senderName}: </span>
                        <span className="message-content">{message.content || message.message}</span>
                        <span className="timestamp">{new Date(message.timestamp).toLocaleString()}</span>
                    </div>
                ))}

                <div className="typing-indicator">
                    <TypingIndicator />
                </div>
                <div className="message-input sendbox">
                    <input
                        type="text"
                        value={newMessage}
                        onChange={(e) => setNewMessage(e.target.value)}
                        onKeyDown={handleTyping}
                        placeholder="Type a message..."
                        disabled={!wsConnected}
                    />
                    <button onClick={sendMessage} className='submit'><i className="fa fa-chevron-right" aria-hidden="true"></i></button>
                </div>
            </div>
            );
};

            export default ChatSession;

