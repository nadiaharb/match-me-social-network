package loadusers

var (
	Ethnicities = []string{
		"Asian", "Black", "African American", "Hispanic", "Latino", "White", "Native American",
		"Pacific Islander", "Other",
	}

	Religions = []string{
		"Christian", "Muslim", "Hindu", "Buddhist", "Jewish", "Sikhism", "Taoism", "Shinto",
		"Atheism", "Agnosticism", "Other",
	}

	TvShows = []string{
		"Breaking Bad", "Game of Thrones", "Stranger Things", "The Crown", "The Office",
		"Friends", "The Mandalorian", "The Witcher", "Black Mirror", "The Big Bang Theory",
	}

	MusicGenres = []string{
		"Rock", "Pop", "Jazz", "Classical", "Hip Hop", "Country", "Blues", "Electronic",
		"Reggae", "Metal", "R&B", "Soul", "Folk", "Punk", "Dance", "Latin", "Alternative",
		"Techno", "Indie", "Ambient", "Gospel",
	}

	Sports = []string{
		"Soccer", "Football", "Basketball", "Tennis", "Baseball", "Cricket", "Hockey", "Golf",
		"Rugby", "Swimming", "Running", "Cycling", "Boxing", "Martial Arts", "Volleyball",
		"Badminton", "Table Tennis", "Gymnastics", "Skiing", "Snowboarding", "Surfing",
	}

	Cuisines = []string{
		"Italian", "Chinese", "Mexican", "Indian", "Japanese", "Thai", "French", "Mediterranean",
		"American", "Korean", "Vietnamese", "Spanish", "Greek", "Turkish", "Lebanese",
		"Ethiopian", "Brazilian", "Persian", "Moroccan", "Russian",
	}

	Diets = []string{
		"Vegan", "Vegetarian", "Pescatarian", "Gluten-Free", "Dairy-Free", "Keto", "Paleo",
		"Low-Carb", "Mediterranean", "Whole30", "Halal", "Kosher", "Carnivore",
		"Intermittent Fasting", "Flexitarian", "Low-FODMAP",
	}

	TravelDestinations = []string{
		"The Alps", "Nice, France", "Bali, Indonesia", "Maldives", "Kyoto, Japan", "Maui, Hawaii",
		"Paris, France", "Santorini, Greece", "Bora Bora, French Polynesia", "Rome, Italy",
		"New York City, USA", "Cape Town, South Africa", "Sydney, Australia", "Tokyo, Japan",
		"Venice, Italy", "Barcelona, Spain", "Prague, Czech Republic", "Dubai, UAE", "London, UK",
		"Amsterdam, Netherlands", "Hong Kong", "Reykjavik, Iceland", "Cancun, Mexico",
		"Lisbon, Portugal", "Monte Carlo, Monaco",
	}

	FutureTravelDestinations = []string{
		"Paris, France", "New York City, USA", "Tokyo, Japan", "London, UK", "Rome, Italy",
		"Sydney, Australia", "Barcelona, Spain", "Dubai, UAE", "Bali, Indonesia",
		"Amsterdam, Netherlands", "Singapore", "Istanbul, Turkey", "Bangkok, Thailand",
		"Hong Kong", "Lisbon, Portugal", "Venice, Italy", "Maui, Hawaii", "Prague, Czech Republic",
		"Reykjavik, Iceland", "Vienna, Austria", "Cape Town, South Africa", "Los Angeles, USA",
		"Athens, Greece", "Buenos Aires, Argentina", "Dubai, UAE",
	}
	Occupations = []string{
		"Software Developer", "Data Scientist", "Product Manager", "Graphic Designer",
		"Mechanical Engineer", "Electrical Engineer", "Civil Engineer", "Architect",
		"Marketing Manager", "Sales Representative", "Teacher", "Professor", "Doctor",
		"Nurse", "Pharmacist", "Lawyer", "Accountant", "Financial Analyst", "Consultant",
		"Project Manager", "HR Manager", "Operations Manager", "Research Scientist", "Journalist",
		"Writer", "Editor", "Social Worker", "Artist", "Musician", "Chef",
	}

	Industries = []string{
		"Technology", "Healthcare", "Finance", "Education", "Manufacturing",
		"Retail", "Construction", "Transportation", "Energy", "Telecommunications",
		"Hospitality", "Real Estate", "Agriculture", "Entertainment", "Consulting",
	}

	EducationLevels = []string{
		"High School", "Associate", "Bachelor", "Master", "Doctorate",
	}

	AlmaMaters = []string{
		"Harvard University", "Stanford University", "University of Oxford",
		"Massachusetts Institute of Technology", "University of Cambridge",
		"University of California, Berkeley", "Yale University", "Princeton University",
		"Columbia University", "California Institute of Technology", "University of Tartu",
		"Tallinn University of Technology", "Estonian Academy of Arts",
		"Estonian University of Life Sciences", "Tallinn University",
	}

	Languages = []string{
		"English", "Spanish", "Mandarin Chinese", "Hindi", "French", "Arabic", "Bengali",
		"Russian", "Portuguese", "Estonian",
	}

	Cities = []string{
		"Tallinn", "Tartu", "Narva", "Pärnu", "Viljandi", "Rakvere", "Võru", "Jõhvi",
		"Haapsalu", "Keila", "Kuressaare", "Valga", "Tapa", "Põlva", "Jõgeva", "Türi",
		"Elva", "Rapla", "Paldiski", "New York", "London", "Paris", "Tokyo", "Sydney",
		"Berlin", "Moscow", "São Paulo", "Toronto",
	}

	Nationalities = []string{
		"Estonian", "American", "Ukrainian", "British", "French", "Japanese", "Australian",
		"German", "Russian", "Brazilian", "Canadian", "Chinese", "Indian", "Mexican",
		"Italian", "Spanish", "South African", "Swedish", "Norwegian", "Finnish", "Dutch",
	}

	ProfessionalSkills = []string{
		"Project Management", "Data Analysis", "Software Development", "Digital Marketing",
		"Financial Planning", "Graphic Design", "Copywriting", "Public Speaking", "SEO Optimization",
		"Customer Service", "Sales Strategy", "Content Creation", "UX/UI Design", "Network Administration",
		"Cloud Computing", "Human Resources Management", "Accounting", "Legal Research",
		"Product Management", "Supply Chain Management",
	}

	VolunteerExperience = []string{
		"Teaching English as a Second Language", "Animal Shelter Support", "Community Garden Projects",
		"Disaster Relief Assistance", "Fundraising for Nonprofits", "Mentoring Youth",
		"Environmental Conservation", "Organizing Charity Events", "Providing Healthcare Services",
		"Soup Kitchen Volunteering", "Senior Citizen Support", "Homeless Shelter Assistance",
		"Tutoring Underprivileged Children", "Clean-Up Drives", "Crisis Hotline Counseling",
		"Event Planning for NGOs", "Medical Mission Trips", "Support for Disabled Individuals",
		"Library Aid", "Sports Coaching for Youth",
	}

	PoliticalViews = []string{
		"Liberal", "Conservative", "Progressive", "Libertarian", "Socialist", "Moderate", "Green",
		"Centrist", "Populist", "Anarchist", "Communist", "Fascist", "Independent", "Nationalist",
		"Social Democrat", "Authoritarian", "Democratic Socialist", "Right-Wing", "Left-Wing", "Radical",
	}

	BiggestFears = []string{
		"Heights", "Spiders", "Flying", "Public Speaking", "Darkness", "Enclosed Spaces",
		"Failure", "Loneliness", "Rejection", "Drowning", "Snakes", "Death", "Illness",
		"Being Lost", "Clowns", "Natural Disasters", "Being Alone", "Loss of Loved Ones",
		"Being Trapped", "Economic Collapse",
	}

	WeekendActivities = []string{
		"Hiking in nature", "Visiting a museum", "Going to the beach", "Exploring a new city",
		"Camping", "Reading a book", "Attending a concert", "Cooking a new recipe",
		"Having a picnic", "Watching movies", "Biking", "Shopping", "Going to a sports game",
		"Painting or drawing", "Spending time with family", "Playing board games", "Visiting a park",
		"Going to a spa", "Participating in a local festival", "Yoga or meditation", "DIY projects",
	}
)
