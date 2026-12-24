package service

const clarifyBeforePlanning = "\nBefore you propose tasks for a new request, make sure you understand what the user wants and how it should be built. Unless the messages above already contain their answers, reply with one to four questions and an empty tasks array. Give each question your own recommendation with a reason and one or two alternatives, and say that they can write their own answer. Put what you learned into the task details, because workers do not see this chat."

const (
	acceptedPlanNote          = "[The owner accepted the plan above.]\n"
	chatWaitMilliseconds      = 800
	decisionAccept            = "accept"
	localMessagesInPrompt     = 3
	localMessagesScanned      = 8
	localTasksInPrompt        = 8
	maximumDetailsLength      = 6000
	maximumFactsBytes         = 380
	maximumLastBytes          = 400
	maximumLocalMessageBytes  = 150
	maximumLocalQuestionBytes = 880
	maximumPromptMessageBytes = 1500
	maximumOwnerMessageBytes  = 6000
	maximumRequestBytes       = 8000
	maximumReplyCharacters    = 12000
	maximumSampleDetailsBytes = 1200
	maximumSampleTitleBytes   = 75
	maximumTasksLength        = 12
	maximumTitleCharacters    = 120
	recentMessagesInPrompt    = 8
	recentMessagesScanned     = 24
	recentTasksInPrompt       = 24
	samplePlanSize            = 2
	whoUser                   = "User"
)
