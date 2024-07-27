import React, { useState, useEffect, useContext, useRef, useCallback } from 'react';
import '../css/chat.css';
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
    const [wsConnected, setWsConnected] = useState(false);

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

                setMessages(prevMessages => {
                    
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
            console.log(`Msg content: ${message.content}`);
            if (message.type === 'chat') {
                console.log('New chat message:', message);
                setMessages(prevMessages => [...prevMessages, message]);
                const userIds = [message.senderId, message.receiverId];
  
                await fetchUserNames(userIds);
            } else if (message.type === 'typing') {
                console.log("tp")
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
                userId: authState.userID,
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
        setTypingUsers((prevTypingUsers) => {
            const newTypingUsers = new Set(prevTypingUsers);
            if (typingMessage.isTyping) {
                newTypingUsers.add(typingMessage.userId);
            } else {
                newTypingUsers.delete(typingMessage.userId);
            }
            return Array.from(newTypingUsers);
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
    const formatTimestamp = (timestamp) => {
        const date = new Date(timestamp);
        return date.toUTCString(); 
    };

    return (
        <div className='chat-wrapper' ref={messageContainerRef}>
        
                {messages.map((message, index) => (
                    <div key={`${message.id || 'Key not found'}-${message.timestamp}-${index}`} className={`message ${message.sender_id=== authState.userID ? 'sent' : 'received'} bubbleWrapper`}>
                        <div className="inlineContainer">
                    
                        <span className="user-id"><i className="fa fa-user-circle" aria-hidden="true"></i> {userNames[message.senderId] || message.senderName}: </span>
                        <div className={message.sender_id === authState.userID ? "ownBubble" : "otherBubble"}>
                {message.content || message.message}
            </div>
                        </div>
                        <span className="timestamp other own">{formatTimestamp(message.timestamp)}</span>
                 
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

