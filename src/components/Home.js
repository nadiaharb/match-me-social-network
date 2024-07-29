import React, { useContext, useEffect,useState } from 'react';
import '../css/home.css';
import { useNavigate, Link } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import { OnlineUsersContext } from '../utils/getStatus';

const Home = () => {
    // Use the context inside the functional component
    const { setAuthState, authState } = useContext(AuthContext);
  const [username, setUsername] = useState(''); // State to hold username
  const navigate = useNavigate();
  const onlineUsers = useContext(OnlineUsersContext);
  useEffect(() => {
    //console.log('Updated online users:', onlineUsers);
  }, [onlineUsers]);


  useEffect(() => {
    // Function to fetch user details
    const fetchUserDetails = async () => {
      try {
        const response = await fetch(`${GO_SERVER}/me`, {
          method: 'GET',
          credentials: 'include',
        });

        if (response.ok) {
          const data = await response.json();
   
          setUsername(data.name); 
        } else {
          console.error('Failed to fetch user details');
        }
      } catch (error) {
        console.error('Error fetching user details:', error);
      }
    };

    fetchUserDetails();
  }, []); 
    
  
    return (
      <div className="home-container">
        <video className="background-video" autoPlay loop muted>
          <source src="http://localhost:8080/public/static/media/video.mp4" type="video/mp4" />
          Your browser does not support the video tag.
        </video>
        <div className="overlay">
            <p>Welcome, {username}!</p>
  <h1 data-text={`Connect to`}>
    <span data-text={`lifelong friendships!`}>
      Connect to<br />lifelong friendships!</span>
  </h1>
</div>
      </div>
    );
  };
  

/*
function Home() {
    const { setAuthState, authState } = useContext(AuthContext);
    const navigate = useNavigate();

    const handleLogout = async () => { // This is placeholder logic!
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
        <div className="home-container">
            <h1>Welcome to Match Me!</h1>
            <p>You've successfully logged in, User ID: {authState.userID}</p>
            <div className="placeholder-content">
                <h2>Your Dashboard</h2>
                <ul>
                    <li><Link to={`/me`}>View your profile</Link></li>
                    <li><Link to={`/recommendations`}>Browse matches</Link></li>
                    <li>Check your messages</li>
                    <li><Link to={`/update_bio`}>Update your preferences</Link></li>
                    <li><Link to={`/incoming_requests`}>Received Requests</Link></li>
                    <li><Link to={`/outgoing_requests`}>Sent Requests</Link></li>
                    <li><Link to={`/connections`}>Connections</Link></li>
                    <li><Link to={`/blacklist`}>Blacklist</Link></li>
                </ul>
            </div>
            <button onClick={handleLogout} className="logout-button">Logout</button>
        </div>
    );
}
*/
export default Home;