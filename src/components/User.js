import React,{useState,useEffect} from "react";
import axios from 'axios';
import { useParams } from "react-router-dom";
const GO_SERVER="http://localhost:8080"

const User = () => {
    const [user, setUser] = useState(null);
    const [about, setAbout]=useState(null)
    const [bio, setBio]=useState(null)
    const { userId } = useParams();
    //get authorized user Id from headers
    const [currentUserId, setCurrentUserId] = useState(null);

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                const currentUserIdFromHeader = "1"// !!!!!Add logic to get current user ID from header
                setCurrentUserId(currentUserIdFromHeader)
                const response = await axios.get(`${GO_SERVER}/api/users/${userId}`);
                setUser(response.data);

                // Fetching the bio data
                const bioResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/bio`);
                setBio(bioResponse.data);
               //Fetch About me
               const aboutResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/profile`);
               setAbout(aboutResponse.data)
               console.log(aboutResponse.data)
            } catch (error) {
                console.error('Error fetching user:', error);
            }
        };
    
        fetchUserData();
    }, [userId]);
    const handleUpdateBio = () => {
        // ADD LOGIC TO UPDATE BIO
        console.log("Update bio clicked");
    };
    const handleAddBio=()=>{
        // ADD LOGIC TO Add BIO
        console.log("Add bio clicked")
    }
    const handleUpdateProfile=()=>{
        console.log("Update profile clicked")
    }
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
                        <button onClick={handleUpdateProfile}>Update Your Profile</button>
                    )}
                </div>
                ):(
                    <p></p>
                )

                }
                {bio ? (
                        <div>
                            <h2>Bio</h2>
                            {Object.entries(bio).map(([key, value]) => (
                                <div key={key}>
                                    <strong>{key}:</strong> {value !== null ? value : 'N/A'}
                                </div>
                            ))}
                            {currentUserId === userId && (
                                <button onClick={handleUpdateBio}>Update Your Bio</button>
                            )}
                        </div>
                    ) : (
                        currentUserId === userId ? (
                            <button onClick={handleAddBio}>Update Your Bio</button>
                        ) : (
                            <p>This user hasn't added any information yet.</p>
                        )
                    )}
                </div>
        ) : (
            <p>Loading...</p>
        )}
    </div>
    );

}

export default User;