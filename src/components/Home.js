import React, { useContext, useEffect } from 'react';
import '../css/app.css';
import { useNavigate } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';

function Home() {
    const { isAuthenticated, setAuth, userID } = useContext(AuthContext);
    const navigate = useNavigate();

    useEffect(() => {
        if (!isAuthenticated) {
            navigate('/login');
        }
    }, [isAuthenticated, navigate]);

    const handleLogout = async () => {
        try {
            const response = await fetch(`${GO_SERVER}/api/logout`, {
                method: 'POST',
                credentials: 'include',
            });
            if (response.ok) {
                setAuth(false);
                navigate('/login');
            } else {
                console.error('Logout failed');
            }
        } catch (error) {
            console.error('Error during logout:', error);
        }
    };

    if (!isAuthenticated) {
        return null; // or a loading spinner
    }

    return (
        <div className="home-container">
            <h1>Welcome to Match Me!</h1>
            <p>You've successfully logged in, User ID: {userID}</p>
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