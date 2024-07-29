import React, { createContext, useState, useEffect, useRef } from 'react';

import { GO_SERVER } from '../config';

export const OnlineUsersContext = React.createContext();

export function OnlineUsersProvider({ children })  {
  const [onlineUsers, setOnlineUsers] = useState({});
  const socketRef = useRef(null);

  useEffect(() => {
    const wsProtocol = GO_SERVER.startsWith('https') ? 'wss:' : 'ws:';
    const wsUrl = `${wsProtocol}//${GO_SERVER.replace(/^https?:\/\//, '')}/ws/users?token=${document.cookie}`;
    //console.log(`Connecting to WebSocket URL: ${wsUrl}`);
    socketRef.current = new WebSocket(wsUrl);
    socketRef.current.onopen = () => {
       // console.log('WebSocket connection established');
        
        // Start heartbeat (ping) mechanism
        const pingInterval = setInterval(() => {
          if (socketRef.current && socketRef.current.readyState === WebSocket.OPEN) {
            socketRef.current.send(JSON.stringify({ type: 'ping' }));
          }
        }, 30000); // Ping every 30 seconds
  
        // Cleanup function to clear the ping interval when component unmounts
        return () => clearInterval(pingInterval);
      };
  
      socketRef.current.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
         // console.log('Received message:', message);
  
          if (message.type === 'onlineUsers') {
            setOnlineUsers(message.payload);
          }
        } catch (error) {
          console.error('Error parsing message:', error);
        }
      };
  
      socketRef.current.onclose = () => {
        console.log('WebSocket connection closed');
      };
  
      socketRef.current.onerror = (error) => {
        console.error('WebSocket error:', error);
      };
  
      // Cleanup function to close the WebSocket connection when component unmounts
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
  