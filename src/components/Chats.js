import React, { useEffect, useState, useContext } from 'react';
import { Link } from 'react-router-dom';
import axios from 'axios';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';

const Chats = () => {
    const [chats, setChats] = useState([]);
    const { authState } = useContext(AuthContext);

    useEffect(() => {
        const fetchChats = async () => {
            try {
                const response = await axios.get(`${GO_SERVER}/api/user/chats`, {
                    headers: {
                        Authorization: `Bearer ${authState.token}`
                    }
                });

                setChats(response.data);
            } catch (error) {
                console.error('Error fetching chats:', error);
            }
        };

        fetchChats();
    }, [authState.token]);

    return (
        <div className="chats">
            <h1>Your Chats</h1>
            <ul>
                {chats.map(chat => (
                    <li key={chat.sessionID}>
                        <Link to={`/chat/${chat.sessionID}`}>{chat.name}</Link>
                    </li>
                ))}
            </ul>
        </div>
    );
};

export default Chats;