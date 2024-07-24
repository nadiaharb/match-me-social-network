import React, { useContext } from 'react';
import '../../css/header.css'; 
import { useNavigate, Link } from 'react-router-dom';
import { AuthContext } from '../AuthContext';
import { GO_SERVER } from '../../config';

const Header = () => {
    const { setAuthState, authState } = useContext(AuthContext);
    const navigate = useNavigate();
  
    const handleLogout = async () => {
      try {
        const response = await fetch(`${GO_SERVER}/api/logout`, {
          method: 'POST',
          credentials: 'include',
        });
        if (response.ok) {
          setAuthState({
            isAuthenticated: false,
            userID: null,
            isLoading: false
          });
          navigate('/login');
        } else {
          console.error('Logout failed');
        }
      } catch (error) {
        console.error('Error during logout:', error);
      }
    };
  
    return (
      <header className="App-header">
        <div className="header-content">
        <button className="nav-toggle btn-nav" onClick={() => document.querySelector('.vertical-nav').classList.toggle('open')}>
        <span className="icon">&#9776;</span> {/* Hamburger icon */}
      </button>
          <img src="http://localhost:8080/public/static/media/logo2.png" alt="Logo" className="logo" />
        
          <p onClick={handleLogout} className="logout-link">Logout</p>
        </div>
      </header>
    );
  };
  
  export default Header;
  
