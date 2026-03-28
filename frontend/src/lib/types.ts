export interface Folder {
	id: number;
	name: string;
	parentID?: number;
	parent?: Folder;
	children?: Folder[];
	medias?: Media[];
	createdAt?: string;
	updatedAt?: string;
}

export interface Media {
	id: number;
	name: string;
	path: string;
	type: string;
	folderID: number;
	folder?: Folder;
}

export type QuizType = 'standard' | 'cross';
export type QuestionType = 'text' | 'image' | 'gaps';
export type AnswerType = 'text' | 'image' | 'free';

export interface QuizConfig {
	id?: number;
	quizID?: number;
	key: string;
	value: string;
	type: string;
}

export interface GapChoice {
	id?: number;
	gapID?: number;
	text: string;
	isCorrect: boolean;
}

export interface Gap {
	id?: number;
	questionID?: number;
	position: number;
	isFreeText: boolean;
	choices?: GapChoice[];
}

export interface Answer {
	id?: number;
	questionID?: number;
	text?: string;
	mediaID?: number;
	media?: Media;
	isCorrect: boolean;
}

export interface Question {
	id?: number;
	quizID?: number;
	text?: string;
	type: QuestionType;
	mediaID?: number;
	media?: Media;
	answerType: AnswerType;
	answers?: Answer[];
	gaps?: Gap[];
}

export interface QuizStat {
	id?: number;
	quizID?: number;
	startedAt?: string;
	finishedAt?: string;
	correctAnswers?: number;
	incorrectAnswers?: number;
}

export interface Quiz {
	id?: number;
	name: string;
	type: QuizType;
	folderID?: number;
	folder?: Folder;
	folders?: Folder[];
	questions?: Question[];
	configs?: QuizConfig[];
	stats?: QuizStat[];
}
