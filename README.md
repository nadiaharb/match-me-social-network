# Match-Me Web

**Match-Me Web** is a full-stack recommendation application designed to connect users based on their profile information. Whether you’re looking for a love interest, professional connections, or even a buddy for a hobby, Match-Me Web facilitates meaningful connections using a sophisticated recommendation algorithm.

## Table of Contents

1. [Project Overview](#project-overview)
2. [Features](#features)
3. [Technical Requirements](#technical-requirements)
4. [Setup](#setup)
   - [Backend Setup](#backend-setup)
   - [Frontend Setup](#frontend-setup)
   - [Database Setup](#database-setup)
5. [Run Servers](#run-servers)
6. [Usage](#usage)
7. [Endpoints](#endpoints)
8. [Matching Algorithm](#matching-algorithm)
9. [Additional Features](#additional-features)
10. [Graphql Playground](#graphql-playground)


## Project Overview

Match-Me Web is designed to help users connect with others based on shared interests, preferences, and characteristics. Users can register, log in, complete their profiles, view recommendations, connect with others, and chat.

## Features

- **Registration & Login**: Secure user registration and login using JWT and bcrypt for password hashing.
- **Profile Management**: Users can create, modify, and complete their profiles with biographical information and preferences.
- **Recommendations**: Users receive a list of up to 10 recommendations based on their profiles.
- **Connections**: Users can request, accept, or dismiss connection requests.
- **Chat**: Real-time chat functionality for connected users, with chat history and notifications for unread messages.
- **Location-Based Matching**: Users receive recommendations based on proximity, with adjustable radius settings.
- **Real-Time Notifications**: Indicators for online status and typing activity.

## Technical Requirements

- **Backend**: Implemented in Go.
- **Frontend**: Implemented in React.
- **Database**: PostgreSQL.
- **Security**: Passwords are hashed with bcrypt, and JWTs manage sessions.
- **Responsiveness**: Application is responsive and works on both mobile and desktop browsers.

## Setup

### Database Setup

1. **Installation**

You must have PostgreSQL installed and running on  local machine or have access to a PostgreSQL server. Instructions for installing PostgreSQL can be found on the PostgreSQL official website. [Download PostgreSQL](https://www.postgresql.org/download/)

2. **Create and Configure PostgreSQL Database**

The application will handle user and database creation for you, but make sure PostgreSQL is installed and running.

### Backend Setup

1. **Clone the Repository**

   ```bash
   git clone https://gitea.kood.tech/nadzeyaharbuzava/match-me.git
   cd match-me-web
   ```

2. **Install Go Dependencies**
    
``` bash
go mod tidy
```

3. **Configure Environment Variables**

Create a .env file in the root directory with the following environment variables:

MATCHER_DB=postgres://<your_postgres_name>:<your_postgres_pswd>@localhost:5432/

GO_SERVER_PORT=:8080

REACT_APP_BACKEND_SERVER=http://localhost:8080

REACT_APP_REACT_SERVER=http://localhost:3000

### Frontend Setup

1. **Install NPM Dependencies**

 ``` bash
npm install
```


## **Run Servers**

Both the backend and frontend servers need to be running for the application to work.

1. **Run the Backend**

This step will initialize the database and create the necessary users and privileges. When you run the command, you will be prompted to configure your database setup.

``` bash
go run match-me-web
```
2. **Prompts Explained**:
  
  - **Prompt 1: Clear the Database**:
``` bash
  Would you like to clear the database? (y/n):
```
If you choose y (yes): The existing database will be cleared, and all current data will be removed.

If you choose n (no): The database will not be cleared, and existing data will be preserved.

 - **Prompt 2: Load Users (Only if you chose n in the previous step)**:
``` bash
  Would you like to load users? (y/n):
```
If you choose y (yes): The system will load 100 fake users into the database.

If you choose n (no): No users will be loaded, and the database will remain as it was.


3. **Run the Frontend**

``` bash
npm run start
```

## Usage

1. **Access the Application**

   - **Frontend**: Open [http://localhost:3000](http://localhost:3000) in your browser.
   - **Backend**: The APIs are available at [http://localhost:8080](http://localhost:8080).

2. **Registration**

Create a new account with a unique email address and password.

3. **Login**

Log in with your registered email and password.

4. **Complete Profile**

Update your bio information and set the location.

5. **Complete Preferences**

Update your preferences.


6.  **View Recommendations**

Access your recommendations and decide to connect or dismiss potential matches.

7. **Connect & Chat**

Send connection requests, accept or reject them, and start chatting with connected users.

## Endpoints

- **GET api/users/{id}**: Returns the user's name and profile picture.
- **GET api/users/{id}/profile**: Returns the user's "about me" information.
- **GET api/users/{id}/bio**: Returns the user's biographical data.
- **GET /me**: Shortcut to /users/{id} for the authenticated user.
- **GET /me/profile**: Shortcut to /users/{id}/profile for the authenticated user.
- **GET /me/bio**: Shortcut to /users/{id}/bio for the authenticated user.
- **GET /recommendations**: Returns a maximum of 10 recommendations, containing only user IDs.
- **GET /connections**: Returns a list of connected profiles, containing only user IDs.

# Matching Algorithm

## The algorithm will:

- **Filter Users by Location**: 
It will first filter users based on their location.
- **Match Preferences with Bio Information**:
It will then compare your preferences with the bio information of other users. If someone’s bio matches your preferences, they will be recommended to you. However, if your bio doesn’t match their preferences, you will not be recommended to them.
- **Friend Requests**:
You can send a friend request to users who are recommended to you. They will decide whether to accept or reject your request.

- **Recommendation Scoring**:
Recommendations start from a base score of 3 points for one field match but can be adjusted to a higher score (e.g., starting from 10 points) for stronger matches.



# Additional Features

- **Online Status Indicator**:  
  Easily see if a user is online or offline, providing real-time updates on their availability.

- **Typing Indicator**:  
  Know when a user is actively typing in the chat, allowing for more dynamic and engaging conversations.

- **Proximity-Based Recommendations**:  
  Get user recommendations based on proximity, leveraging GPS coordinates to connect you with nearby users.

## Database Setup

To populate the database with 100 users, you need to uncomment a specific line in the `main.go` file:

```go
// UNCOMMENT TO INSERT 100 USERS
// loadusers.GenerateData()
```

Route to DB diagram:

``` bash
http://localhost:8080/diagram
```

# Graphql Playground

## Overview
The Match-Me GraphQL API serves as an efficient and optimized data provider for the Match-Me mobile application. This API enhances the original web browser MVP by minimizing data usage, which is crucial for users with costly mobile data plans. By leveraging GraphQL, the API reduces the number of requests and optimizes payload sizes, providing a seamless and data-efficient user experience.


## Features

- **GraphQL API**:  

Exposes the full server functionality via GraphQL, eliminating the need for RESTful endpoints for the mobile application.

- **Optimized Data Usage**:  

Designed to minimize data consumption by allowing use cases to be achieved with a single request.

- **Dual API Support**:  

Both GraphQL and REST APIs are available simultaneously, ensuring flexibility in API consumption.

- **Developer Mode**: 

The server application supports a flag to run in developer mode (e.g., with -d), enabling access to the GraphQL playground for testing and development purposes.

- **Real-Time Functionality**: 

Implements some  real-time updates using GraphQL subscriptions as a bonus.

## Functional Requirements

You must be logged in or have the token included in the headers of the playground at all times when running queries, mutations, or subscriptions. To access playground run app in developer mode with flag -d:

``` bash
go run main.go -d
```
To login run frontend server simultaneously:

``` bash
npm start
```

OR add token to headers on graphql playground page:

``` bash
{
  "Authorization": "Bearer <your token>"
}
```

Graphql playground page available at:

``` bash
http://localhost:8080/
```

All queries, mutations, and subscriptions are saved in the graph/playground_queries folder in their respective .txt files for your convenience. They can be easily copied and pasted into the playground.