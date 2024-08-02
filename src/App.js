import './css/app.css';
import React from 'react';
import { BrowserRouter as Router, Route, Routes, useLocation } from 'react-router-dom';
// This looks disgusting but apparently this DOM router handles navigation between diff pages/cmpnts
import Login from './components/Login';
import ProtectedRoute from './components/ProtectedRoute';
import Home from './components/Home';  // Example of a protected component
import User from './components/User';
import Recs from './components/Recs'
import Cons from './components/Cons'
import Chats from './components/Chats'
import ChatSession from './components/ChatSession';
import UpdateBio from './components/UpdateBio';
import IncomingRequests from './components/IncomingRequests'
import OutgoingRequests from './components/OutgoingRequests'
import Blacklist from './components/Blacklist';
import SetLocation from './components/SetLocation';
import Navigation from './components/common/Navigation';
import Header from './components/common/Header';
import Footer from './components/common/Footer';
import UpdateSearchBio  from './components/SearchBio';
import { OnlineUsersProvider } from './utils/getStatus';


function App() {
  return (
    <div className="App">
      <Router>
        <ConditionalLayout>
          <Routes>
            <Route path="/login" element={<Login />} />
            <Route path="/" element={<Login />} />
            <Route path="/home" element={
              <ProtectedRoute>
                <Home />
              </ProtectedRoute>
            } />
            <Route path="/chats" element={
              <ProtectedRoute>
                <Chats />
              </ProtectedRoute>
            } />
            <Route path="/chat/:sessionId/:connectedUserId" element={<ChatSession />} />
            <Route path="/recommendations" element={<Recs />} />
            <Route path="/connections/:userId" element={<Cons />} />
            <Route path="/connections" element={<Cons />} />
            <Route path="/users/:userId" element={<User />} />
            <Route path="/me" element={<User />} />
            <Route path="/update_bio" element={<UpdateBio />} />
            <Route path="/update_search_bio" element={<UpdateSearchBio />} />
            <Route path="/set_location" element={<SetLocation />} />
            <Route path="/incoming_requests" element={<IncomingRequests />} />
            <Route path="/outgoing_requests" element={<OutgoingRequests />} />
            <Route path="/blacklist" element={<Blacklist />} />
            <Route path="/incoming_requests/:userId" element={<IncomingRequests />} />
            <Route path="/outgoing_requests/:userId" element={<OutgoingRequests />} />
          </Routes>
        </ConditionalLayout>
      </Router>
    </div>
  );
}

function ConditionalLayout({ children }) {
  const location = useLocation();
  const isLoginPage = location.pathname === '/login' || location.pathname === '/';

  return (
    <>
      {!isLoginPage && <Header />}
      <div className="main-content">
        {!isLoginPage && <Navigation />}
        <div className="content">
          {isLoginPage ? (
            children
          ) : (
            <OnlineUsersProvider>
              {children}
            </OnlineUsersProvider>
          )}
        </div>
      </div>
      {!isLoginPage && <Footer />}
    </>
  );
}
export default App;
