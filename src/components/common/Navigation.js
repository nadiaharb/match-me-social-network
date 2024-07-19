import React, {useState} from 'react';

import { useLocation } from 'react-router-dom';
import '../../css/navigation.css'

const Navigation = () => {
  const location = useLocation(); 

  return (
  
   
    <nav className="vertical-nav">
      
      <ul>
        <li className={location.pathname === '/home' ? 'active' : ''}>
          <a href="/home">Home</a>
        </li>
        <li className={location.pathname === '/chats' ? 'active' : ''}>
          <a href="/chats">Chats</a>
        </li>
        <li className={location.pathname === '/me' ? 'active' : ''}>
          <a href="/me">View Profile</a>
        </li>
        <li className={location.pathname === '/recommendations' ? 'active' : ''}>
          <a href="/recommendations">Browse Matches</a>
        </li>
        <li className={location.pathname === '/connections' ? 'active' : ''}>
          <a href="/connections">Connections</a>
        </li>
        <li className={location.pathname === '/update_bio' ? 'active' : ''}>
          <a href="/update_bio">Update Preferences</a>
        </li>
        <li className={location.pathname === '/incoming_requests' ? 'active' : ''}>
          <a href="/incoming_requests">Incoming Requests</a>
        </li>
        <li className={location.pathname === '/outgoing_requests' ? 'active' : ''}>
          <a href="/outgoing_requests">Outgoing Requests</a>
        </li>
      </ul>
    </nav>
  
  );
};

export default Navigation;