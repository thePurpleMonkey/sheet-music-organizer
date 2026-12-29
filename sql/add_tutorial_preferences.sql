CREATE TABLE IF NOT EXISTS tutorial_preferences
(
	user_id INT REFERENCES users(user_id) ON DELETE CASCADE,
	page VARCHAR(32) NOT NULL CHECK (page IN ('collections', 'setlists')),
	enabled BOOLEAN NOT NULL,
	PRIMARY KEY (user_id, page)
);
