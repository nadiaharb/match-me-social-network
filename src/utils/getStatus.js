import React, { createContext, useState, useEffect, useRef } from 'react';

export const WebSocketContext = createContext();

export const WebSocketProvider = ({ children }) => {
    const [isOnline, setIsOnline] = useState(false);
    const socketRef = useRef(null);
useEffect((userId) => {
    const wsProtocol = GO_SERVER.startsWith('https') ? 'wss:' : 'ws:';
    const wsUrl = `${wsProtocol}//${GO_SERVER.replace(/^https?:\/\//, '')}/ws/users?token=${document.cookie}`;
    console.log(`Connecting to WebSocket URL: ${wsUrl}`);
    
    socketRef.current = new WebSocket(wsUrl);

    socketRef.current.onopen = () => {
        console.log('WebSocket connection established');
        setIsOnline(true);

        // Start heartbeat (ping) mechanism
        const pingInterval = setInterval(() => {
            if (socketRef.current && socketRef.current.readyState === WebSocket.OPEN) {
                socketRef.current.send(JSON.stringify({ type: 'ping' }));
            }
        }, 30000); // Ping every 30 seconds

        return () => clearInterval(pingInterval); // Clean up interval on unmount
    };

    socketRef.current.onmessage = (event) => {
        const message = JSON.parse(event.data);
    console.log('Received message:', message);

    if (message.type === 'pong') {
        console.log('Received pong from server');
       // setIsOnline(true); // Mark user as online
    } else  {
        const activeUserIds = message.userIds;
        if (activeUserIds.includes(userId)) {
            setIsOnline(true); // Mark user as online
        } else {
            setIsOnline(false); // Mark user as offline
        }
    }
    };

    socketRef.current.onclose = () => {
        console.log('WebSocket connection closed');
        setIsOnline(false); // Mark as offline
    };

    socketRef.current.onerror = (error) => {
        console.error('WebSocket error:', error);
    };

    return () => {
        if (socketRef.current) {
            socketRef.current.close();
        }
    };
}, [])
return (
    <WebSocketContext.Provider value={{ isOnline, socketRef }}>
        {children}
    </WebSocketContext.Provider>
);
}