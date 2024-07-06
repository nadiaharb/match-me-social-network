import React, {useEffect,useState} from 'react';
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';


const AcceptRequest = ({ userId, acceptedUserId }) => {
    const [currentUserId, setCurrentUserId] = useState(null);

    useEffect(() => {
        // Simulating current user ID from headers
        const currentUserIdFromHeader = "1";
        setCurrentUserId(currentUserIdFromHeader);
    }, []);

    const sendData = async () => {
        try {
            const response = await axios.put(`${GO_SERVER}/api/users/${userId}/incominglist`, {
                acceptedUserId: acceptedUserId
            });

            // Show alert upon successful data submission
            alert('Data sent successfully');
        } catch (error) {
            console.error('Error sending data:', error);
        }
    };

    useEffect(() => {
        if (currentUserId && userId) {
            sendData();
        }
    }, [currentUserId, userId]); 

    return null; 
};

export default AcceptRequest;