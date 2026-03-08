I am a hiring manager and I have 4-5 openings and I keep getting new openings every day. I have a talent sourcer in my team who goes through resumes on LinkedIn and other portals and shares them in the Slack. I keep having this manual task of screening the resume that the talent sourcer has put so I want to build a system where I have a Slack bot which can go back and get it summarised by this AI system that I want to create.
This AI system essentially needs to have three components:

1. Slack bot which calls the agent with the resume file.
2. A file which contains the requirements kind of person I want to hire in that position and a few basic criteria on each opening's requirements. I can probably give a JD or something if that is helps.
3. Summarizer: This summarizer will pulled data from PDF resume and it checks with match criteria. It needs to go through the resume and give me a short summary of 5-10 lines how good the candidate is and a recommendation on whether we can go ahead with interviews for this candidate or drop the profile.

4. First step: I want to discuss with the agent and understand how to build the system.
5. Post that I want to create a server using Go which can have a few APIs for this purpose.
6. Once it works in API mode then we'll go ahead and integrate with Slack.
