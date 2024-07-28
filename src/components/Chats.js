import React, { useEffect, useState, useContext } from 'react';
import { Link } from 'react-router-dom';import axios from "../axiosConfig"
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import { useNavigate } from 'react-router-dom';
import { OnlineUsersContext } from '../utils/getStatus';

const Chats = () => {
    const [chats, setChats] = useState([]);
    const { authState } = useContext(AuthContext);
    const userId = authState.userID;
    const navigate = useNavigate();
    const [isOnline, setIsOnline] = useState(false);
    const onlineUsers = useContext(OnlineUsersContext);
  


    useEffect(() => {
        const fetchChats = async () => {
            try {
                const response = await axios.get(`${GO_SERVER}/api/users/${userId}/chats`, {
                    headers: {
                        Authorization: `Bearer ${authState.token}`
                    }
                });
                
                const chatsData = response.data;
                setChats(chatsData);
                console.log(chatsData);

                // Fetch participants for each chat
                const updatedChats = await Promise.all(chatsData.map(async (chat) => {
                    // Exclude the current userId from participants
                    const participants = chat.participants.filter(participant => participant.user_id !== userId);
                    
                    // Fetch details for remaining participants
                    const participantsDetails = await Promise.all(participants.map(async (participant) => {
                        try {
                            const participantResponse = await axios.get(`${GO_SERVER}/api/users/${participant.user_id}`, {
                                headers: {
                                    Authorization: `Bearer ${authState.token}`
                                }
                            });
                            return {
                                ...participant,
                                details: participantResponse.data
                            };
                        } catch (error) {
                            console.error('Error fetching participant details:', error);
                            return participant;
                        }
                    }));

                    return {
                        ...chat,
                        participants: participantsDetails
                    };
                }));

                setChats(updatedChats);
            } catch (error) {
                console.error('Error fetching chats:', error);
            }
        };

        fetchChats();
    }, [authState.token]);


    const startChat = async (connectedUserID) => {
        try {
          const response = await axios.post(`/api/chat/sessions/init`, {
            user1ID: authState.userID,
            user2ID: connectedUserID
          });
          console.log(`User1, User2 ${authState.userID, connectedUserID}`)
          if (response.data && response.data.sessionID) {
            navigate(`/chat/${response.data.sessionID}/${connectedUserID}`);
          } else {
            console.error('Failed to create chat session');
          }
        } catch (error) {
          console.error('Error starting chat:', error);
        }
      };

    return (
        <div className="recs-container">
            {chats.length > 0 ? (
                <ul className="recs-ul">
                    {chats.map(chat => (
                        <li key={chat.id}>
                            <div className="wrapper">
                                <div className="top-icons"></div>
                                <div className="profile">
                                {chat.participants.map(participant => (
    <div key={participant.userID} className="participant-info">
        <img 
            src={`${GO_SERVER}${participant.details?.profile_picture || '/path/to/default/profile/pic'}`} 
            alt="Profile" 
            className="thumbnail" 
        />
        <div className="check">
            <i className="fas fa-check"></i>
        </div>
        <a href={`/users/${participant.user_id}`} rel="noopener noreferrer">
            <h3 className="name">{participant.details?.name || `User ${participant.user_id}`}</h3>
        </a>
        <div className="status-container" style={{justifyContent: 'center', paddingBottom: '1rem'}}>
            <div className="online-indicator">
                <span className="blink" style={{
                    backgroundColor: onlineUsers[participant.user_id] ? '#0fcc45' : 'red'
                }}></span>
                <h4 className="online-text">{onlineUsers[participant.user_id] ? 'Online' : 'Offline'}</h4>
            </div>
        </div>
    </div>
))}

                                    {authState.userID === userId && (
                                        <>
                                            <button
                                                type="button"
                                                style={{ fontSize: '1.5rem' }}
                                                className="btn"
                                                onClick={() => startChat(chat.id)}
                                            >
                                                Start Chatting
                                            </button>
                                        </>
                                    )}
                                </div>
                            </div>
                        </li>
                    ))}
                </ul>
            ) : (
                <div className="no-recs-container" style={{ height: '80vh' }}>
                    <div id="no-rec-msg" style={{ display: 'block' }}>
                        {authState.userID === userId ? (
                            <p>You have no chats at the moment. Explore recommendations to start chatting!</p>
                        ) : (
                            <p>No chats at the moment.</p>
                        )}
                        <img
                            src="http://localhost:8080/public/static/media/logo.png"
                            alt="Logo"
                            style={{ height: '30rem', paddingTop: '5rem' }}
                        />
                    </div>
                </div>
            )}
        </div>
    );
};
export default Chats;

/*
 <div className="recs-container">

      {userConnections.length > 0 ? (
        <ul className="recs-ul">
          {userConnections.map((item) => (
            <li key={item.user.id}>
              <div className="wrapper">
                <div className="top-icons"></div>
                <div className="profile" style={{ marginTop: '0' }}>
                  <img src={`${GO_SERVER}${item.user.profile_picture}`} alt="Profile" className="thumbnail" />
                  {authState.userID === userId ? (
                    <div className="check">
                      <i className="fas fa-check"></i>
                    </div>
                  ) : (
                    <div className="check" style={{ bottom: '5.5em' }}>
                      <i className="fas fa-check"></i>
                    </div>
                  )}
                  <a href={`/users/${item.user.id}`} rel="noopener noreferrer">
                    <h3 className="name">{item.user.name}</h3>
                  </a>
                  {authState.userID === userId && (
                    <>
                      <button
                        type="button"
                        style={{ fontSize: '1.5rem' }}
                        className="btn"
                        onClick={() => handleDeleteConnection(item.user.id)}
                      >
                        Disconnect
                      </button>
                      <button
                        type="button"
                        style={{ fontSize: '1.5rem' }}
                        className="btn"
                        onClick={() => startChat(item.user.id)}
                      >
                        Start Chatting
                      </button>
                    </>
                  )}
                </div>
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <div className="no-recs-container" style={{ height: '80vh' }}>
          <div id="no-rec-msg" style={{ display: 'block' }}>
            {authState.userID === userId ? (
              <p>You have no connections at the moment. Explore recommendations to grow your network!</p>
            ) : (
              <p>No connections at the moment.</p>
            )}
            <img
              src="http://localhost:8080/public/static/media/logo.png"
              alt="Logo"
              style={{ height: '30rem', paddingTop: '5rem' }}
            />
          </div>
        </div>
      )}
    </div>
  );
};
*/