import React, { useContext, useEffect,useState } from 'react';
import '../css/home.css';
import { useNavigate, Link } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';

const Home = () => {
    // Use the context inside the functional component
    const { setAuthState, authState } = useContext(AuthContext);
  const [username, setUsername] = useState(''); // State to hold username
  const navigate = useNavigate();

  useEffect(() => {
    // Function to fetch user details
    const fetchUserDetails = async () => {
      try {
        const response = await fetch(`${GO_SERVER}/me`, {
          method: 'GET',
          credentials: 'include',
        });

        if (response.ok) {
          const data = await response.json();
   
          setUsername(data.name); 
        } else {
          console.error('Failed to fetch user details');
        }
      } catch (error) {
        console.error('Error fetching user details:', error);
      }
    };

    fetchUserDetails();
  }, []); 
    
  
    return (
      <div className="home-container">
        <video className="background-video" autoPlay loop muted>
          <source src="https://rr3---sn-ixh7yn7d.googlevideo.com/videoplayback?expire=1721428997&ei=pZeaZsjNC_azkucPqeeF2Ag&ip=54.163.181.173&id=o-AD0NL_qfOaIAbgviGFrCOkHiZO_S83cEItQyRhf3ooI4&itag=18&source=youtube&requiressl=yes&xpc=EgVo2aDSNQ%3D%3D&bui=AXc671JERVMotXpaLiOqxA_GGhkEUayvhkMFyWw5z8yWK-_auuLRMdDeyXcATsy1VIj84LQomcK9s0zn&spc=NO7bAeO5rbjO_5VoRnzUT5Fi3SCklK9nPIeaCuae-mjJ3oIdlmile3oB1Hvlsds&vprv=1&svpuc=1&mime=video%2Fmp4&ns=Z_NOMKuLJtAJxBtd2hRdFCAQ&rqh=1&cnr=14&ratebypass=yes&dur=18.831&lmt=1685659573506739&c=WEB&sefc=1&txp=6219224&n=-wzXvo8GQg-jeg&sparams=expire%2Cei%2Cip%2Cid%2Citag%2Csource%2Crequiressl%2Cxpc%2Cbui%2Cspc%2Cvprv%2Csvpuc%2Cmime%2Cns%2Crqh%2Ccnr%2Cratebypass%2Cdur%2Clmt&sig=AJfQdSswRQIgcsCKA19l70vSRm0t7lJkEBQ1SKsEyGGCFgXSMd0Vj6cCIQDFBzqj-FmlivWNam8oH4M8Ix9cx1ocUL6JZLtUwlbY6w%3D%3D&rm=sn-p5qeez76&rrc=104,80&fexp=24350516,24350517&req_id=db5f14c9a48da3ee&ipbypass=yes&redirect_counter=2&cm2rm=sn-uxap5xx-uaal7l&cms_redirect=yes&cmsv=e&mh=eg&mip=176.118.7.17&mm=29&mn=sn-ixh7yn7d&ms=rdu&mt=1721407254&mv=m&mvi=3&pl=22&lsparams=ipbypass,mh,mip,mm,mn,ms,mv,mvi,pl&lsig=AHlkHjAwRgIhANXLCwYcLNWivu_Jw1VsJip7-n505L0d-XJHp9Z4ECqcAiEAxZAYgEZKsuCqtagp3wbVDbCGE6hogZ1QVX2gm16O0_c%3D" type="video/mp4" />
          Your browser does not support the video tag.
        </video>
        <div className="overlay">
            <p>Welcome, {username}!</p>
  <h1 data-text={`Connect to`}>
    <span data-text={`lifelong friendships!`}>
      Connect to<br />lifelong friendships!</span>
  </h1>
</div>
      </div>
    );
  };
  

/*
function Home() {
    const { setAuthState, authState } = useContext(AuthContext);
    const navigate = useNavigate();

    const handleLogout = async () => { // This is placeholder logic!
        try {
            const response = await fetch(`${GO_SERVER}/api/logout`, {
                method: 'POST',
                credentials: 'include',
            });
            if (response.ok) {
                setAuthState({
                    isAuthenticated: false,
                    userID: null,
                    isLoading: false
                });
                navigate('/login');
            } else {
                console.error('Logout failed');
            }
        } catch (error) {
            console.error('Error during logout:', error);
        }
    };
    return (
        <div className="home-container">
            <h1>Welcome to Match Me!</h1>
            <p>You've successfully logged in, User ID: {authState.userID}</p>
            <div className="placeholder-content">
                <h2>Your Dashboard</h2>
                <ul>
                    <li><Link to={`/me`}>View your profile</Link></li>
                    <li><Link to={`/recommendations`}>Browse matches</Link></li>
                    <li>Check your messages</li>
                    <li><Link to={`/update_bio`}>Update your preferences</Link></li>
                    <li><Link to={`/incoming_requests`}>Received Requests</Link></li>
                    <li><Link to={`/outgoing_requests`}>Sent Requests</Link></li>
                    <li><Link to={`/connections`}>Connections</Link></li>
                    <li><Link to={`/blacklist`}>Blacklist</Link></li>
                </ul>
            </div>
            <button onClick={handleLogout} className="logout-button">Logout</button>
        </div>
    );
}
*/
export default Home;