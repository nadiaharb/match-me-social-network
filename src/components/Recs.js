import React, { useState, useEffect, useContext } from "react";
//import axios from 'axios';
import axios from "../axiosConfig"
import { REACT_SERVER, GO_SERVER } from '../config';
import { AuthContext } from './AuthContext';

const Recs = () => {
    const { authState } = useContext(AuthContext);
    const currentUserId=authState.userID;
   // const [currentUserId, setCurrentUserId] = useState(null);
    const [userRecs, setUserRecs] = useState([]);

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                // Simulating current user ID from headers
               // const currentUserIdFromHeader = authState.userID;
               // setCurrentUserId(currentUserIdFromHeader);
                //console.log(currentUserId)

                // Fetch recommendations
                const responseRecs = await axios.get(`${GO_SERVER}/recommendations`);
                const { recommended_users_ids } = responseRecs.data;
                // console.log(responseRecs.data)

                // Function to fetch user data
                
                const fetchUserDetails = async (userId) => {
                    try {
                        const [userResponse, profileResponse, bioResponse] = await Promise.all([
                            axios.get(`${GO_SERVER}/api/users/${userId}`),
                            axios.get(`${GO_SERVER}/api/users/${userId}/profile`),
                            axios.get(`${GO_SERVER}/api/users/${userId}/bio`)
                        ]);
                          
                        return {
                            user: userResponse.data,
                            profile: profileResponse.data,
                            bio: bioResponse.data
                        };
                    } catch (error) {
                        console.error(`Error fetching data for user ID ${userId}:`, error);
                        return null;
                    }
                };

                // Fetch data for all recommended users
                const recommendedUsersData = await Promise.all(
                    recommended_users_ids.map(fetchUserDetails)
                );

                // Filter out any null values in case of errors
                const validRecommendedUsersData = recommendedUsersData.filter(userData => userData !== null);

                // Update state with combined data
                setUserRecs(validRecommendedUsersData);
                // console.log(validRecommendedUsersData)
            } catch (error) {
                console.error('Error fetching user recommendations data:', error);
            }
        };

        fetchUserData();
    }, []); // Empty dependency array to run once on mount

    const handleDeleteRecommendation = async (recommendedUserId) => {
        try {
            await axios.put(`${GO_SERVER}/api/users/${currentUserId}/recommendations`, {
                senderId: currentUserId,
                recommendedUserId: recommendedUserId,
                action: "delete"
            });
            const updatedRecs = await axios.get(`${GO_SERVER}/recommendations`);
            setUserRecs(updatedRecs.data);
        } catch (error) {
            console.error('Error deleting recommendation:', error);
        }
    };

    const handleUpdateRecommendation = async () => {
        try {
             // console.log("update reqs", currentUserId);
            const responseRecs = await axios.get(`${GO_SERVER}/update_recommendations`);
          //  console.log(responseRecs.data);

            const { recommended_users_ids } = responseRecs.data;
            if (recommended_users_ids.length===0){
                document.getElementById("no_rec_msg").innerHTML=`You don't have any recommendations. Please update your bio, set or update your location, or widen your search radius to improve your recommendations.`
                return
            }
            const fetchUserDetails = async (userId) => {
                try {
                    const [userResponse, profileResponse, bioResponse] = await Promise.all([
                        axios.get(`${GO_SERVER}/api/users/${userId}`),
                        axios.get(`${GO_SERVER}/api/users/${userId}/profile`),
                        axios.get(`${GO_SERVER}/api/users/${userId}/bio`)
                    ]);
                    return {
                        user: userResponse.data,
                        profile: profileResponse.data,
                        bio: bioResponse.data
                    };
                } catch (error) {
                    console.error(`Error fetching data for user ID ${userId}:`, error);
                    return null;
                }
            };

            const recommendedUsersData = await Promise.all(
                recommended_users_ids.map(fetchUserDetails)
            );
            const validRecommendedUsersData = recommendedUsersData.filter(userData => userData !== null);

            setUserRecs(validRecommendedUsersData);
        } catch (error) {
            console.error('Error sending request:', error);
        }
    };

    return (
        <div>
            <h1>Recommended</h1>
            <p>Update your match list</p>
            <button onClick={() => handleUpdateRecommendation()}>Start scanning</button>
            {userRecs.length > 0 ? (
                <ul>
                    {userRecs.map((item, index) => (
                        <li key={item.user.id}>
                            <div>
                                <a href={`${REACT_SERVER}/users/${item.user.id}`} rel="noopener noreferrer">
                                    ID: {item.user.id}
                                </a>
                            </div>
                            <div>Name: {item.user.name}</div>
                            <div>Profile Picture: <img src={`${GO_SERVER}${item.user.profile_picture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} /></div>
                            <div>About Me: {item.profile.about_me}</div>
                            <div>
                                Bio:
                                <ul>
                                    {Object.entries(item.bio).map(([key, value]) => (
                                        key !== 'user_id' && (
                                            <li key={key}>{key}: {value}</li>
                                        )
                                    ))}
                                </ul>
                            </div>
                            <button onClick={() => handleDeleteRecommendation(item.user.id)}>Delete</button>
                            
                        </li>
                    ))}
                </ul>
                
            ) : (
                <p id="no_rec_msg"></p>
            )}
        </div>
    );
};


export default Recs