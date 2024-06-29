import React, { useContext } from 'react';
import '../css/app.css';  // We'll add some styles for this component
import { useNavigate } from 'react-router-dom';
import { AuthContext } from './AuthContext';

function Home() {
    const { auth, setAuth } = useContext(AuthContext);
    const navigate = useNavigate();

    const handleLogout = () => {
        // Clear the auth state
        setAuth(false);
        // Redirect to login page
        navigate('/login');
    };

    if (!auth) {
        // If not authenticated, redirect to login page
        navigate('/login');
        return null;
    }

    return (
        <div className="home-container">
            <h1>Welcome to Match Me!</h1>
            <p>You've successfully logged in.</p>
            <div className="placeholder-content">
                <h2>Your Dashboard</h2>
                <ul>
                    <li>View your profile</li>
                    <li>Browse matches</li>
                    <li>Check your messages</li>
                    <li>Update your preferences</li>
                </ul>
            </div>
            <button onClick={handleLogout} className="logout-button">Logout</button>
        </div>
    );
}

export default Home;