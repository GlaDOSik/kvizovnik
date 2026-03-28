const en = {
	nav: {
		brand: 'Kvizovnik',
		quizzes: 'Quizzes',
		folders: 'Folders',
	},
	confirm: {
		defaultTitle: 'Are you sure?',
		defaultConfirm: 'Delete',
		cancel: 'Cancel',
		permanentDelete: '"{name}" will be permanently deleted.',
	},
	folders: {
		title: 'Folders',
		newFolder: '+ New Folder',
		cancel: 'Cancel',
		uploadMedia: 'Upload Media',
		uploading: 'Uploading…',
		home: 'Home',
		deleteFolder: 'Delete folder',
		deleteFile: 'Delete file',
		noFolders: 'No folders yet.',
		createFolder: 'Create a folder',
		folderNamePlaceholder: 'Folder name…',
		loading: 'Loading…',
		sectionFolders: 'Folders',
		sectionSubfolders: 'Subfolders',
		mediaCount: 'Media ({count})',
		dropUploading: 'Uploading…',
		dropLabel: 'Drag & drop files here',
		dropHint: 'or click to browse · images & sounds',
		errors: {
			load: 'Failed to load folders',
			open: 'Failed to open folder',
			create: 'Failed to create folder',
			deleteFolder: 'Failed to delete folder',
			deleteMedia: 'Failed to delete media',
		},
	},
	quizzes: {
		title: 'Quizzes',
		newQuiz: '+ New Quiz',
		loading: 'Loading quizzes…',
		noQuizzes: 'No quizzes yet.',
		createFirst: 'Create your first quiz',
		takeQuiz: 'Take Quiz',
		edit: 'Edit',
		delete: 'Delete',
		deleteTitle: 'Delete quiz?',
		errors: {
			load: 'Failed to load quizzes',
			delete: 'Failed to delete quiz',
		},
	},
	quizNew: {
		title: 'New Quiz',
		cancel: 'Cancel',
		quizName: 'Quiz Name',
		quizNamePlaceholder: 'Enter quiz name',
		quizType: 'Quiz Type',
		standard: 'Standard',
		cross: 'Cross (Image-based)',
		mediaFolder: 'Media Folders',
		selectFolder: '— Select a folder —',
		noFoldersAvailable: 'No folders available — create a folder first.',
		creating: 'Creating…',
		createQuiz: 'Create Quiz',
		errors: {
			nameRequired: 'Name is required',
			create: 'Failed to create quiz',
		},
	},
	quizEdit: {
		loading: 'Loading…',
		takeQuiz: 'Take Quiz',
		saved: 'Saved!',
		crossSettings: 'Cross Quiz Settings',
		folderLabel: 'Folder:',
		folderIdLabel: 'Folder ID:',
		incorrectAnswersCount: 'Incorrect answers count',
		readdWrongAnswer: 'Re-add wrong answer',
		enabled: 'Enabled',
		variantRegex: 'Variant regex',
		variantRegexHint: 'Regex that matches the variant specifier in filenames (e.g. \\([0-9]*\\) groups "cat (1).jpg", "cat (2).jpg" → answer "cat").',
		foldersLabel: 'Folders',
		addFolder: 'Add folder…',
		noFoldersSelected: 'No folders selected.',
		questionCount: 'Question count',
		questionCountHint: '0 = all images',
		questionsCount: 'Questions ({count})',
		noQuestions: 'No questions yet.',
		imageQuestion: '(image question)',
		questionMeta: 'Type: {type} · Answer: {answerType} · {count} answer(s)',
		addQuestion: 'Add Question',
		questionText: 'Question Text',
		questionTextPlaceholder: 'Enter question…',
		questionType: 'Question Type',
		typeText: 'Text',
		typeImage: 'Image',
		typeGaps: 'Gaps',
		answerType: 'Answer Type',
		textChoices: 'Text choices',
		imageChoices: 'Image choices',
		freeText: 'Free text',
		answers: 'Answers',
		checkCorrect: '(check correct)',
		markAsCorrect: 'Mark as correct',
		answerPlaceholder: 'Answer {n}',
		removeAnswer: 'Remove',
		addAnswer: '+ Add Answer',
		attemptsCount: 'Quiz Attempts ({count})',
		noAttempts: 'No attempts yet. Take the quiz to see stats!',
		attemptsLabel: 'Attempts',
		totalTime: 'Total time',
		successRate: 'Success rate',
		lastAttempts: 'Last {count} attempt{s}',
		started: 'Started',
		duration: 'Duration',
		correct: 'Correct',
		incorrect: 'Incorrect',
		errors: {
			load: 'Failed to load quiz',
			save: 'Failed to save',
			saveConfig: 'Failed to save config',
			questionTextRequired: 'Question text is required',
			atLeastTwoAnswers: 'At least 2 answers are required',
			addQuestion: 'Failed to add question',
		},
	},
	quizTake: {
		loading: 'Loading quiz…',
		backToQuiz: 'Back to quiz',
		questions: '{count} question{s}',
		images: '{count} image{s}',
		startQuiz: 'Start Quiz',
		questionProgress: 'Question {current} of {total}',
		crossPrompt: 'What is shown in this image?',
		correct: 'Correct!',
		wrong: 'Wrong.',
		seeResults: 'See Results',
		next: 'Next →',
		typeAnswer: 'Type your answer…',
		submit: 'Submit',
		correctAnswer: 'The correct answer is: {answer}',
		quizComplete: 'Quiz Complete!',
		score: 'Score',
		correctLabel: 'Correct',
		wrongLabel: 'Wrong',
		totalLabel: 'Total',
		playAgain: 'Play Again',
		errors: {
			load: 'Failed to load quiz',
			noFolder: 'This cross quiz has no folder assigned.',
			noMedia: 'No media in the selected folder.',
		},
	},
};

export default en;

export type Translations = {
	nav: { brand: string; quizzes: string; folders: string };
	confirm: { defaultTitle: string; defaultConfirm: string; cancel: string; permanentDelete: string };
	folders: {
		title: string; newFolder: string; cancel: string; uploadMedia: string; uploading: string;
		home: string; deleteFolder: string; deleteFile: string; noFolders: string; createFolder: string;
		folderNamePlaceholder: string; loading: string; sectionFolders: string; sectionSubfolders: string;
		mediaCount: string; dropUploading: string; dropLabel: string; dropHint: string;
		errors: { load: string; open: string; create: string; deleteFolder: string; deleteMedia: string };
	};
	quizzes: {
		title: string; newQuiz: string; loading: string; noQuizzes: string; createFirst: string;
		takeQuiz: string; edit: string; delete: string; deleteTitle: string;
		errors: { load: string; delete: string };
	};
	quizNew: {
		title: string; cancel: string; quizName: string; quizNamePlaceholder: string; quizType: string;
		standard: string; cross: string; mediaFolder: string; selectFolder: string;
		noFoldersAvailable: string; creating: string; createQuiz: string;
		errors: { nameRequired: string; create: string };
	};
	quizEdit: {
		loading: string; takeQuiz: string; saved: string; crossSettings: string; folderLabel: string;
		folderIdLabel: string; incorrectAnswersCount: string; readdWrongAnswer: string; enabled: string;
		variantRegex: string; variantRegexHint: string;
		foldersLabel: string; addFolder: string; noFoldersSelected: string;
		questionCount: string; questionCountHint: string;
		questionsCount: string; noQuestions: string; imageQuestion: string; questionMeta: string;
		addQuestion: string; questionText: string; questionTextPlaceholder: string; questionType: string;
		typeText: string; typeImage: string; typeGaps: string; answerType: string; textChoices: string;
		imageChoices: string; freeText: string; answers: string; checkCorrect: string; markAsCorrect: string;
		answerPlaceholder: string; removeAnswer: string; addAnswer: string; attemptsCount: string;
		noAttempts: string; attemptsLabel: string; totalTime: string; successRate: string;
		lastAttempts: string; started: string; duration: string; correct: string; incorrect: string;
		errors: {
			load: string; save: string; saveConfig: string; questionTextRequired: string;
			atLeastTwoAnswers: string; addQuestion: string;
		};
	};
	quizTake: {
		loading: string; backToQuiz: string; questions: string; images: string; startQuiz: string;
		questionProgress: string; crossPrompt: string; correct: string; wrong: string;
		seeResults: string; next: string; typeAnswer: string; submit: string; correctAnswer: string;
		quizComplete: string; score: string; correctLabel: string; wrongLabel: string; totalLabel: string;
		playAgain: string;
		errors: { load: string; noFolder: string; noMedia: string };
	};
};
