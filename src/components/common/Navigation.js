import React, {useState} from 'react';

import { useLocation } from 'react-router-dom';
import '../../css/navigation.css'

const Navigation = () => {
  const location = useLocation(); 

  return (
  
   
    <nav className="vertical-nav">
      
      <ul>
        <li className={location.pathname === '/home' ? 'active' : ''}>
         <a href="/home"><i className="fa fa-home" aria-hidden="true"></i> Home</a>
        </li>
        <li className={location.pathname === '/chats' ? 'active' : ''}>
          <a href="/chats"><i className="fa fa-commenting" aria-hidden="true"></i> Chats</a>
        </li>
        <li className={location.pathname === '/me' ? 'active' : ''}>
          <a href="/me"><i className="fa fa-user" aria-hidden="true"></i> View Profile</a>
        </li>
        <li className={location.pathname === '/recommendations' ? 'active' : ''}>
          <a href="/recommendations"><i className="fa fa-address-card" aria-hidden="true"></i> Browse Matches</a>
        </li>
        <li className={location.pathname === '/connections' ? 'active' : ''}>
          <a href="/connections"><i className="fa fa-users" aria-hidden="true"></i> Connections</a>
        </li>
        <li className={location.pathname === '/update_bio' ? 'active' : ''}>
          <a href="/update_bio"><i className="fa fa-tasks" aria-hidden="true"></i> Update Your Bio</a>
        </li>
        <li className={location.pathname === '/update_search_bio' ? 'active' : ''}>
          <a href="/update_search_bio"><i className="fa fa-tasks" aria-hidden="true"></i> Update Preferences</a>
        </li>
        <li className={location.pathname === '/incoming_requests' ? 'active' : ''}>
          <a href="/incoming_requests"><i className="fa fa-arrow-circle-right" aria-hidden="true"></i> Incoming Requests</a>
        </li>
        <li className={location.pathname === '/outgoing_requests' ? 'active' : ''}>
          <a href="/outgoing_requests"><i className="fa fa-arrow-circle-left" aria-hidden="true"></i> Outgoing Requests</a>
        </li>
      </ul>
    </nav>
  
  );
};

export default Navigation;