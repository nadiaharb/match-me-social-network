import React, { useState, useEffect, useContext } from 'react';
import { useNavigate } from 'react-router-dom';
//import axios from 'axios';
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';
import axios from "../axiosConfig"
import { AuthContext } from './AuthContext';
import { OnlineUsersContext } from '../utils/getStatus';

const Cons = () => {
  const { authState } = useContext(AuthContext);
  const [userConnections, setUserConnections] = useState([]);
  const { userId: paramUserId } = useParams();
  const userId = paramUserId || authState.userID;
  const navigate = useNavigate();
  const [uiState, setUiState] = useState({
    validationStatus: null
  });
  const onlineUsers = useContext(OnlineUsersContext);
  useEffect(() => {
    //console.log('Updated online users:', onlineUsers);
  }, [onlineUsers]);
  useEffect(() => {

    if (!authState.isLoading && authState.userID !== null) {
      const fetchUserData = async () => {
        try {
          const fetchUserDetails = async (userId) => {
            try {
              const [userResponse, profileResponse] = await Promise.all([
                axios.get(`${GO_SERVER}/api/users/${userId}`),
                axios.get(`${GO_SERVER}/api/users/${userId}/profile`),
              ]);

              return {
                user: userResponse.data,
                profile: profileResponse.data,
              };
            } catch (error) {
              if (error.response && error.response.status === 404) {
                setUiState(prevState => ({ ...prevState, validationStatus: 'unauthorized' }));
                throw new Error('Unauthorized');
              } else {
                console.error(`Error fetching data for user ID ${userId}:`, error);
                return null;
              }
            }
          };

          const responseRecs = await axios.get(`${GO_SERVER}/api/users/${userId}/connections`);
          const { connected_users_ids } = responseRecs.data;

          const connectedUsersData = await Promise.all(
            connected_users_ids.map(fetchUserDetails)
          );

          const validConnectedUsersData = connectedUsersData.filter(userData => userData !== null);

          setUserConnections(validConnectedUsersData);
          setUiState(prevState => ({ ...prevState, validationStatus: 'authorized' }));
        } catch (error) {
          console.error('Error fetching user connections data:', error);
          if (error.response && error.response.status === 404) {
            setUiState(prevState => ({ ...prevState, validationStatus: 'unauthorized' }));
          }
        }
      };

      fetchUserData();
    }
  }, [authState.userID, authState.isLoading, userId]); // Only run effect if userId changes

  const handleDeleteConnection = async (connectedUserId) => {
    try {
      await axios.put(`/api/users/${userId}/connections`, {
        action: "delete",
        senderId: authState.userID,
        receiverId: connectedUserId
      });

      // Update the userConnections state by removing the deleted connection
      setUserConnections(prevConnections =>
        prevConnections.filter(connection => connection.user.id !== connectedUserId)
      );
    } catch (error) {
      console.error('Error deleting connection:', error);
    }
  };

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

  const { validationStatus } = uiState;
  if (validationStatus === 'unauthorized') {
    return <p>Unauthorized access</p>;
  }

  return (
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


export default Cons;

