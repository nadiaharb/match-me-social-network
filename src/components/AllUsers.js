import React, { useState, useEffect,useContext } from "react";
import axios from "../axiosConfig"
import { REACT_SERVER, GO_SERVER } from '../config';
import { AuthContext } from './AuthContext';

const AllUsers = () => {
    const { authState } = useContext(AuthContext);
    const [users, setUsers] = useState([]);
    const [incomingList, setIncomingList] = useState([]);
    const [outgoingList, setOutgoingList] = useState([]);
 

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                if (!authState.userID) {
                    console.log('authState.userID is null');
                    return; // Exit early if userID is null
                }

                const currentUserId = authState.userID;
                console.log(currentUserId);

                // Fetch all users
                const usersResponse = await axios.get(`${GO_SERVER}/api/users`);
                const usersData = usersResponse.data;

                // Fetch incoming and outgoing lists for the authenticated user
                const incomingListResponse = await axios.get(`${GO_SERVER}/api/users/${currentUserId}/incominglist`);
                const outgoingListResponse = await axios.get(`${GO_SERVER}/api/users/${currentUserId}/outgoinglist`);

                const incomingListData = incomingListResponse.data.senders_ids || [];
                const outgoingListData = outgoingListResponse.data.receivers_ids || [];
               
               // console.log(incomingListResponse.data.senders_ids, outgoingListResponse.data.receivers_ids)

                // Update state with fetched data
                setUsers(usersData);
                setIncomingList(incomingListData);
                setOutgoingList(outgoingListData);
            } catch (error) {
                console.error('Error fetching data:', error);
            }
        };

        fetchUserData();
    }, [authState.userID]); // Include authState.userID in dependencies to trigger fetch on change
    const handleSendRequest = async (userId) => {
        try {
           // console.log(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`);
            //console.log(`Receiver: ${userId}`);

            await axios.put(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`, {
                sender: parseInt(authState.userID, 10),
                receiver: parseInt(userId, 10),
            });

            const updatedOutgoingRequestsResponse = await axios.get(
                `${GO_SERVER}/api/users/${authState.userID}/outgoinglist`
            );

            setOutgoingList(updatedOutgoingRequestsResponse.data.receivers_ids || []);
            
        } catch (error) {
            console.error('Error sending request:', error);
            if (error.response) {
                // The request was made and the server responded with a status code
                // that falls out of the range of 2xx
                console.error('Error data:', error.response.data);
                console.error('Error status:', error.response.status);
                console.error('Error headers:', error.response.headers);
            } else if (error.request) {
                // The request was made but no response was received
                console.error('Error request:', error.request);
            } else {
                // Something happened in setting up the request that triggered an Error
                console.error('Error message:', error.message);
            }
        }
    };

const handleAcceptRequest = async(userIdToAccept,action) => {
    
    console.log(`Accepted request from user ${authState.userID}`);
    try {
        await axios.put(`${GO_SERVER}/api/users/${authState.userID}/incominglist`, {
            acceptedUserId: userIdToAccept,
            action: action
        });
        // alert('Data sent successfully');
        const updatedResponse = await axios.get(`${GO_SERVER}/api/users/${authState.userID}/incominglist`);
        const usersResponse = await axios.get(`${GO_SERVER}/api/users`);
        setUsers(usersResponse.data)
        setIncomingList(updatedResponse.data.receivers_ids || []);//data.receivers_ids
        console.log(updatedResponse.data.receivers_ids)
    } catch (error) {
        console.error('Error sending request:', error);
    }
};

    return (
        <div>
            <h1>All Users</h1>
            <ul>
                {users.map(user => (
                    <li key={user.ID}>
                        <div> <a href={`${REACT_SERVER}/users/${user.ID}`} rel="noopener noreferrer">
                ID: {user.ID}
            </a>
                        </div>
                        <div>Name: {user.Name}</div>
                        <div>
                            Profile Picture: <img src={`${GO_SERVER}${user.ProfilePicture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} />
                        </div>
                        <div>About Me: {user.AboutMe}</div>
                        {incomingList.includes(user.ID) && (
    <>
        <button onClick={() => handleAcceptRequest(user.ID, "accept")}>Accept Request</button>
        <button onClick={() => handleAcceptRequest(user.ID, "decline")}>Decline Request</button>
    </>
)}
                        {outgoingList.includes(user.ID) && <p>Your request to {user.Name} is pending</p>}
                        {!incomingList.includes(user.ID) && !outgoingList.includes(user.ID) && (
                            <button onClick={() => handleSendRequest(user.ID)}>Send Request</button>
                        )}
                    </li>
                ))}
            </ul>
            
        </div>
    );
};

export default AllUsers;