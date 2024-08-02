import React, { useEffect, useState, useContext } from 'react';
import '../css/recs.css'
import axios from "../axiosConfig"
import { useParams } from 'react-router-dom';
import { GO_SERVER } from '../config';
import AcceptRequest from '../utils/incomingListUtils';
import { AuthContext } from './AuthContext';
import { REACT_SERVER } from '../config';
import { OnlineUsersContext } from '../utils/getStatus';

const IncomingRequests = () => {
    const { authState } = useContext(AuthContext);
    const style = {
        display: 'block'
      };
      const style_cont = {
        height: '80vh'
      };

  
    const [incomingReqs, setIncomingReqs] = useState(null)
   
    const userId =authState.userID;
    const onlineUsers = useContext(OnlineUsersContext);
    useEffect(() => {
      //console.log('Updated online users:', onlineUsers);
    }, [onlineUsers]);
    useEffect(() => {
        if (!authState.isLoading) {
            const userId = authState.userID;
            const fetchUserData = async () => {
                try {
                    const response = await axios.get(`${GO_SERVER}/api/users/${userId}/incominglist`);
                    setIncomingReqs(response.data);
                } catch (error) {
                    console.error('Error fetching user recommendations data:', error);
                }
            };
            fetchUserData();
        }
    }, [authState.isLoading, userId, authState.userID]);
    const handleRequest = async (userIdToAccept, action) => {
        try {
            await axios.put(`${GO_SERVER}/api/users/${userId}/incominglist`, {
                acceptedUserId: userIdToAccept,
                action: action
            });
            // alert('Data sent successfully');
            const updatedResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/incominglist`);
            setIncomingReqs(updatedResponse.data);
        } catch (error) {
            console.error('Error sending request:', error);
        }
    };

    return (
        <div className="recs-container">
        {incomingReqs && incomingReqs.senders_ids !== null ? (
            <ul className="recs-ul">
                {incomingReqs.sender_users.map((user) => (
                    <li key={user.ID}>
                        <div className="wrapper">
                            <div className="top-icons"></div>
                            <div className="profile">
                                <img
                                    src={`${ GO_SERVER }${user.ProfilePicture}`}
                                    alt={user.Name}
                                    className="thumbnail"
                                />
                                <div className="check">
                                    <i className="fas fa-check"></i>
                                </div>
                                <a 
                                    href={`${REACT_SERVER}/users/${user.ID}`} 
                                    rel="noopener noreferrer"
                                >
                                    <h3 className="name">{user.Name}</h3>
                                </a>
                                {authState.userID === userId && (
                                    <div>
                                        <button
                                            type="button" 
                                            className="btn"
                                            onClick={() => handleRequest(user.ID, "accept")}
                                            value={user.ID}
                                        >
                                            Accept
                                        </button>
                                        <button
                                            type="button" 
                                            className="btn"
                                            onClick={() => handleRequest(user.ID, "decline")}
                                            value={user.ID}
                                        >
                                            Decline
                                        </button>
                                    </div>
                                )}
                            </div>
                        </div>
                    </li>
                ))}
            </ul>
        ) : (
            <div className="no-recs-container" style={style_cont}>
                <div id="no-rec-msg" style={{ display: 'block' }}>
                    <p>You have no new friend requests at the moment. Check back later or explore new connections to grow your network!</p>
                    <img 
                        src="http://localhost:8080/public/static/media/logo.png" 
                        alt="Logo" 
                        style={{ height: '30rem', paddingTop: '5rem' }} 
                    />
                </div>
            </div>
        )}
    </div>
    
    )
}


export default IncomingRequests