import React,{useState,useEffect} from "react";
import axios from 'axios';
import { useParams } from "react-router-dom";
import UpdateProfileModal from '../utils/profileUtils';

const GO_SERVER="http://localhost:8080"
const User = () => {
    const [user, setUser] = useState(null);
    const [about, setAbout] = useState(null);
    const [bio, setBio] = useState(null);
    const [currentUserId, setCurrentUserId] = useState(null);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const { userId } = useParams();

    const handleCloseModal = () => {
        setIsModalOpen(false);
    };
    const handleProfileUpdate = async (updatedUser) => {
        setUser(updatedUser);
        setAbout({ about_me: updatedUser.aboutMe });
    };

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                // Simulating current user ID from headers
                const currentUserIdFromHeader = "1";
                setCurrentUserId(currentUserIdFromHeader);

                // Fetch user data
                const response = await axios.get(`${GO_SERVER}/api/users/${userId}`);
                setUser(response.data);

                // Fetch about me data
                const aboutResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/profile`);
                setAbout(aboutResponse.data);

                // Fetch bio data
                const bioResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/bio`);
                setBio(bioResponse.data);
            } catch (error) {
                console.error('Error fetching user data:', error);
            }
        };

        fetchUserData();
    }, [userId]);
    
    const handleUpdateBio = () => {
        // Implement logic to update bio
        console.log("Update bio clicked");
    };

    const handleAddBio = () => {
        // Implement logic to add bio
        console.log("Add bio clicked");
    };

    const handleUpdateProfile = () => {
        // Implement logic to update profile
        console.log("Update profile clicked");
        setIsModalOpen(true);
    };

    return (
        <div>
            {user ? (
                <div>
                    <h1>User Profile</h1>
                    <div>ID: {user.id}</div>
                    <div>Name: {user.name}</div>
                    <div>Profile Picture: <img src={`${GO_SERVER}${user.profile_picture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} /></div>
                    {about ? (
                        <div>
                            <h2>About</h2>
                            <div>{about.about_me}</div>
                            {currentUserId === userId && (
                                <>
                                    <button onClick={handleUpdateProfile}>Update Your Profile</button>
                                    <UpdateProfileModal
                                        userId={userId}
                                        isOpen={isModalOpen}
                                        onClose={handleCloseModal}
                                        existingName={user.name}
                                        existingAboutMe={about.about_me}
                                         existingProfilePic={user.profile_picture}
                                         onProfileUpdate={handleProfileUpdate}
                                        
                                    />
                                </>
                            )}
                        </div>
                    ) : (
                        <p>Loading about...</p>
                    )}
                    {bio ? (
                        <div>
                            <h2>Bio</h2>
                            {Object.entries(bio).map(([key, value]) => (
                                <div key={key}>
                                    <strong>{key}:</strong> {value !== null ? value : 'N/A'}
                                </div>
                            ))}
                            {currentUserId === userId ? (
                                <button onClick={handleUpdateBio}>Update Your Bio</button>
                            ) : (
                               <p></p>
                            )}
                        </div>
                    ) : (
                        <p>The  bio information hasn't been added yet.</p>
                    )}
                </div>
            ) : (
                <p>Loading user profile...</p>
            )}
        </div>
    );
}
export default User;