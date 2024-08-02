import React, { createContext, useState, useEffect, useRef } from 'react';

import { GO_SERVER } from '../config';

export const OnlineUsersContext = React.createContext();

export function OnlineUsersProvider({ children }) {
  const [onlineUsers, setOnlineUsers] = useState({});
  const socketRef = useRef(null);

  useEffect(() => {
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${wsProtocol}//${GO_SERVER.replace(/^https?:\/\//, '')}/ws/users`;
    socketRef.current = new WebSocket(wsUrl);

    socketRef.current.onopen = () => {
      const pingInterval = setInterval(() => {
        if (socketRef.current && socketRef.current.readyState === WebSocket.OPEN) {
          socketRef.current.send(JSON.stringify({ type: 'ping' }));
        }
      }, 30000);

      return () => clearInterval(pingInterval);
    };

    socketRef.current.onmessage = (event) => {
      const message = JSON.parse(event.data);
      if (message.type === 'onlineUsers') {
        setOnlineUsers(message.payload);
      }
    };

    socketRef.current.onclose = () => {
      console.log('WebSocket connection closed');
    };

    socketRef.current.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    return () => {
      if (socketRef.current) {
        socketRef.current.close();
      }
    };
  }, []);

  return (
    <OnlineUsersContext.Provider value={onlineUsers}>
      {children}
    </OnlineUsersContext.Provider>
  );
}