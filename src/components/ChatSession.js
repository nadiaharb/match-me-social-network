import React, { useState, useEffect, useContext, useRef, useCallback } from 'react';
import '../css/chat.css';
import { useParams } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import axios from "../axiosConfig";
import { OnlineUsersContext } from '../utils/getStatus';
// wsMessages and dbMessages are separate due to time zone processing concerns. It felt more logical to contain dates as UTC and then do any necessary processing on the frontend
// However our ws messages needed separate processing.

const ChatSession = () => {
    const { sessionId, connectedUserId } = useParams();
    const { authState } = useContext(AuthContext);
    const [dbMessages, setDbMessages] = useState([]);
    const [wsMessages, setWsMessages] = useState([]);
    const [newMessage, setNewMessage] = useState('');
    const [isTyping, setIsTyping] = useState(false);
    const [typingUsers, setTypingUsers] = useState([]);
    const [wsConnected, setWsConnected] = useState(false);
    const onlineUsers = useContext(OnlineUsersContext);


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

    useEffect(() => {
        const container = messageContainerRef.current;
        if (container) {
            container.scrollTop = container.scrollHeight;
        }
    }, [dbMessages, wsMessages]);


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
                console.log(userRequests.data)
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
            //  console.log("Trying to fetch messages.")
            const response = await axios.get(`/api/chat/sessions/${sessionId}/messages?page=${page}&pageSize=20`);
            if (response.data == null) {
                return
            }
            if (response.data && Array.isArray(response.data.messages)) {
                const newMessages = response.data.messages.reverse();
                //console.log("New messages array:", newMessages);

                setDbMessages(prevMessages => {
                    const updatedMessages = [...newMessages, ...prevMessages];
                    return Array.from(new Map(updatedMessages.map(item => [item.id, item])).values());
                });
                setTotalPages(response.data.totalPages);
                setCurrentPage(response.data.currentPage);
                setTotalCount(response.data.totalCount);

                const userIds = newMessages.flatMap(msg => [msg.sender_id, msg.receiver_id]);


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
        if (wsConnected) {
            console.log("WebSocket is connected. Marking all messages as read.");
            markAllMessagesAsRead();
        }
    }, [wsConnected, dbMessages, wsMessages, markAllMessagesAsRead]);

    useEffect(() => {
        const wsProtocol = GO_SERVER.startsWith('https') ? 'wss:' : 'ws:';
        const wsUrl = `${wsProtocol}//${GO_SERVER.replace(/^https?:\/\//, '')}/ws/chat/${sessionId}?token=${document.cookie}`;
        // console.log(`Connecting to WebSocket URL: ${wsUrl}`);

        socketRef.current = new WebSocket(wsUrl);

        socketRef.current.onopen = () => {
            //console.log('WebSocket connection established');
            setWsConnected(true);
            markAllMessagesAsRead();
        };

        socketRef.current.onmessage = async (event) => {
            //  console.log('WebSocket message received:', event.data);
            const message = JSON.parse(event.data);
            //console.log(`Msg content: ${message.content || message.type}`);
            if (message.type === 'chat' && message.content.length >= 1) { // length filter added to discard read indicator updates as blank messages being added.
                //  console.log('New chat message:', message);
                message.timestamp = new Date(message.timestamp).toLocaleString() // Convert UTC to Local time!
                setWsMessages(prevMessages => [...prevMessages, message]);
                const userIds = [message.senderId, message.receiverId]; // Fetch receiver also just incase.
                await fetchUserNames(userIds);
            } else if (message.type === 'typing') {
                // console.log('Handling typing indicators')
                const userIds = [message.senderId]; // Fetch receiver also just incase.
                await fetchUserNames(userIds);
                handleTypingIndicator(message);
            } else if (message.type === 'chat') {
                console.log("Chat messsage emitted which has no content")
                // console.log(`Msg UUID: ${message.UUID}`)
                handleReadIndicator(message);
            }
        };

        socketRef.current.onclose = () => {
            //  console.log('WebSocket connection closed');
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
                sessionId: parseInt(sessionId, 10),
                readBy: [authState.userID], // Mark as read by the sender
            };

            socketRef.current.send(JSON.stringify(message));
            //markMessageAsRead(message);
            setNewMessage('');
        } catch (error) {
            console.error('Error sending message:', error);
        }
    };

    const markMessageAsRead = (message) => {
        if (wsConnected && (!message.readBy.includes(authState.userID))) {
            //  console.log('markMessageAsRead called with message:', message);
            // console.log('Marking message as read:', message.id);
            socketRef.current.send(JSON.stringify({
                type: "read",
                sessionId: parseInt(sessionId, 10),
                messageId: message.id
            }));
        }
    };

    const markAllMessagesAsRead = useCallback(() => {
        // Once user loads chat all messages are marked as read.
        const unreadMessages = [...dbMessages, ...wsMessages].filter(
            (message) => !message.readBy.includes(authState.userID)
        );

        unreadMessages.forEach((message) => {
            socketRef.current.send(JSON.stringify({
                type: "read",
                sessionId: parseInt(sessionId, 10),
                messageId: message.id
            }));
        });

    }, [dbMessages, wsMessages, authState.userID, sessionId]);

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
        //  console.log("Handling typing")
        setTypingUsers((prevTypingUsers) => {
            const newTypingUsers = new Set(prevTypingUsers);
            if (typingMessage.isTyping) {
                //  console.log("Setting state to isTyping")
                newTypingUsers.add(typingMessage.senderId);
            } else {
                //  console.log("Deleting isTyping state")
                newTypingUsers.delete(typingMessage.senderId);
            }
            //   console.log(`Typing users: ${newTypingUsers}`)
            return newTypingUsers;
        });
    }, []);

    const handleReadIndicator = useCallback((readMessage) => {
        setDbMessages((prevMessages) =>
            prevMessages.map((message) => {
                if (message.id === readMessage.id) {
                    return { ...message, readBy: readMessage.readBy };
                }
                return message;
            })
        );
        setWsMessages((prevMessages) =>
            prevMessages.map((message) => {
                if (message.id === readMessage.id) {
                    return { ...message, readBy: readMessage.readBy };
                }
                return message;
            })
        );
    }, []);

    const TypingIndicator = () => {
        if (typingUsers.length === 0) {
            return null;
        }

        const typingUsersArray = Array.from(typingUsers);
        if (typingUsersArray.length === 1) {
            const typingUser = userNames[typingUsersArray[0]] || typingUsersArray[0];
            return <p>{typingUser} is typing...</p>;
        } else if (typingUsersArray.length === 2) {
            const user1 = userNames[typingUsersArray[0]] || typingUsersArray[0];
            const user2 = userNames[typingUsersArray[1]] || typingUsersArray[1];
            return <p>{user1} and {user2} are typing...</p>;
        }
    };


    return (
        <div ref={messageContainerRef} className="chat-wrapper">
            <div className="online-indicator">
                <span className="user-id" style={{ color: "white", paddingRight: '2rem' }}><i className="fa fa-user-circle" aria-hidden="true" style={{ color: "white" }}></i> {userNames[connectedUserId]} </span>
                <span className="blink" style={{
                    backgroundColor: onlineUsers[connectedUserId] ? '#0fcc45' : 'red'
                }}></span>
                <h4 className="online-text" style={{ color: "white" }}>{onlineUsers[connectedUserId] ? 'Online' : 'Offline'}</h4>
            </div>
            {dbMessages.map((message, index) => (


                <div
                    key={`${message.id || 'Msg not found'}-${message.timestamp}-${index}`}
                    className={`message ${message.sender_id === authState.userID ? 'sent' : 'received'} bubbleWrapper`}
                    onMouseEnter={() => markMessageAsRead(message)}
                >
                    <div className="inlineContainer">

                        <span className="user-id"><i className="fa fa-user-circle" aria-hidden="true"></i> {userNames[message.senderId] || message.senderName}: </span>
                        <div className={message.sender_id === authState.userID ? "ownBubble" : "otherBubble"}>
                            {message.content || message.message}
                        </div>
                        <span className="read-indicator">
                            {(Array.isArray(message.readBy) && message.readBy.includes(authState.userID))
                                ? <i className="fa fa-eye" aria-hidden="true" style={{ color: 'green', paddingTop: '2rem' }}></i>
                                : <i className="fa fa-eye-slash" aria-hidden="true" style={{ color: 'red', paddingTop: '2rem' }}></i>}
                        </span>
                    </div>
                    <span className="timestamp other own">
                        {new Date(message.timestamp).toLocaleString()}
                    </span>

                </div>

            ))}
            {wsMessages.map((message, index) => (
                <div
                    key={`${message.id || 'Key not found'}-${message.timestamp}-${index}`}

                    className={`message ${String(message.senderId) === String(authState.userID) ? 'sent' : 'received'} bubbleWrapper`}
                    onMouseEnter={() => markMessageAsRead(message)}
                >
                    <div className="inlineContainer">

                        <span className="user-id"><i className="fa fa-user-circle" aria-hidden="true"></i> {userNames[message.senderId] || message.senderName}: </span>
                        <div className={String(message.senderId) === String(authState.userID) ? "ownBubble" : "otherBubble"}>
                            {message.content || message.message}
                        </div>
                        <span className="read-indicator">
                            {(Array.isArray(message.readBy) && message.readBy.includes(authState.userID))
                                ? <i className="fa fa-eye" aria-hidden="true"></i>
                                : <i className="fa fa-eye-slash" aria-hidden="true"></i>}
                        </span>
                    </div>


                    <span className="timestamp other own">{new Date(message.timestamp).toLocaleString()}</span>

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
                    onKeyDown={(e) => {
                        handleTyping();
                        if (e.key === 'Enter' && newMessage.length >= 1) {
                            sendMessage();
                        }
                    }}
                    minLength="1"
                    placeholder="Type a message..."
                    disabled={!wsConnected}
                />
                <button onClick={() => newMessage.length >= 1 && sendMessage()} className="submit" disabled={newMessage.length < 1}>
                    <i className="fa fa-chevron-right" aria-hidden="true"></i>
                </button>
            </div>
        </div>
    );

};

export default ChatSession;

