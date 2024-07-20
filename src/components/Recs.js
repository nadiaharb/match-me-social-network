import React, { useState, useEffect, useContext } from "react";
import '../css/recs.css'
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
                      
                        ]);
                          
                        return {
                            user: userResponse.data,
                            profile: profileResponse.data,
                         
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
                document.getElementById("no-rec-msg").style.display='block'
                document.getElementById("no-rec-msg").innerHTML=`
                <h2>No Recommendations Yet!</h2>
        <p>It looks like we don't have any matches for you at the moment. To help improve your recommendations:</p>
        <ul>
            <li>Update Your Bio: Make sure your profile is complete and up-to-date.</li>
            <li>Set or Update Your Location: Ensure your location is accurate to find more relevant matches.</li>
            <li>Widen Your Search Radius: Consider expanding your search to include more potential matches.</li>
        </ul>
        <p>By making these updates, you'll increase your chances of finding great recommendations!</p>
         <img 
                        src="http://localhost:8080/public/static/media/logo.png" 
                        alt="Logo" 
                        style="height:30rem; paddingTop: 5rem;" }} 
                    />
                `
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
        <div className="recs-container">
    <button onClick={() => handleUpdateRecommendation()} className="btn">
        Update Matches
    </button>
    
    {userRecs.length > 0 ? (
        <ul className="recs-ul">
            {userRecs.map((item) => (
                <li key={item.user.id}>
                    <div className="wrapper" style={{height:'33rem'}}>
                        <div className="top-icons"></div>
                        <div className="profile">
                            <img 
                                src={`${GO_SERVER}${item.user.profile_picture}`} 
                                alt="Profile" 
                                className="thumbnail"
                            />
                            <div className="check">
                                <i className="fas fa-check"></i>
                            </div>
                            <h3 className="name">{item.user.name}</h3>
                            <a 
                                href={`${REACT_SERVER}/users/${item.user.id}`} 
                                rel="noopener noreferrer"
                            >
                                <button type="button" className="btn">
                                    Check Profile
                                </button>
                            </a>
                            <button 
                                type="button" 
                                className="btn" 
                                onClick={() => handleDeleteRecommendation(item.user.id)}
                            >
                                Dismiss Match
                            </button>
                        </div>
                        <div className="about">
                            {item.profile.about_me}
                        </div>
                    </div>
                </li>
            ))}
        </ul>
    ) : (
        <div className="no-recs-container">
        <p id="no-rec-msg"></p>
        </div>
    )}
</div>
    );
    
};


export default Recs


/*
 <div className="recs-container">
       
            
            <button onClick={() => handleUpdateRecommendation()} className="btn">Update Matches</button>
            
            {userRecs.length > 0 ? (
                <ul className="recs-ul">
                    {userRecs.map((item, index) => (
                        <li key={item.user.id}>
                           
                                <div className="wrapper">
                                    <div className="top-icons"></div>
                                    <div className="profile">
                                        <img src={${GO_SERVER}${item.user.profile_picture}} alt="Profile" className="thumbnail"/>
                                        <div className="check"><i className="fas fa-check"></i></div>
                                        <h3 className="name">{item.user.name}</h3>
                                       
                                        <a href={${REACT_SERVER}/users/${item.user.id}} rel="noopener noreferrer"> <button type="button" className="btn" >Check Profile</button></a>
                                        <button type="button" className="btn" onClick={() => handleDeleteRecommendation(item.user.id)}>Dismiss Match</button>
                                    
                                    
                                    </div>
                                    <div className="about">
                                     {item.profile.about_me}
                                    </div>
                                </div>
                            
                        </li>
                    ))}
                </ul>
            ) : (
                <p id="no_rec_msg">No recommendations available.</p>
            )}
        </div>
    );
    */