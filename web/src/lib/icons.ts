// Ícones em pixel do pacote pixelarticons (MIT). Só os usados entram no build.
import arrowLeft from 'pixelarticons/svg/arrow-left.svg?raw';
import arrowUp from 'pixelarticons/svg/arrow-up.svg?raw';
import arrowRight from 'pixelarticons/svg/arrow-right.svg?raw';
import board from 'pixelarticons/svg/layout.svg?raw';
import moon from 'pixelarticons/svg/moon.svg?raw';
import more from 'pixelarticons/svg/more-vertical.svg?raw';
import skill from 'pixelarticons/svg/book-open.svg?raw';
import project from 'pixelarticons/svg/git-branch.svg?raw';
import agent from 'pixelarticons/svg/robot.svg?raw';
import check from 'pixelarticons/svg/check.svg?raw';
import clock from 'pixelarticons/svg/clock.svg?raw';
import close from 'pixelarticons/svg/close.svg?raw';
import github from 'pixelarticons/svg/github.svg?raw';
import integration from 'pixelarticons/svg/plug.svg?raw';
import hand from 'pixelarticons/svg/hand.svg?raw';
import loader from 'pixelarticons/svg/loader.svg?raw';
import plus from 'pixelarticons/svg/plus.svg?raw';
import sun from 'pixelarticons/svg/sun.svg?raw';
import pr from 'pixelarticons/svg/git-pull-request.svg?raw';
import trash from 'pixelarticons/svg/trash.svg?raw';
import download from 'pixelarticons/svg/download.svg?raw';
import terminal from 'pixelarticons/svg/terminal.svg?raw';
import copy from 'pixelarticons/svg/copy.svg?raw';
import cpu from 'pixelarticons/svg/cpu.svg?raw';
import key from 'pixelarticons/svg/key.svg?raw';
import settings from 'pixelarticons/svg/settings-cog.svg?raw';
import logout from 'pixelarticons/svg/logout.svg?raw';
import user from 'pixelarticons/svg/user.svg?raw';
import warning from 'pixelarticons/svg/warning-diamond.svg?raw';
import zap from 'pixelarticons/svg/zap.svg?raw';

export const icons = {
	'arrow-left': arrowLeft,
	'arrow-right': arrowRight,
	'arrow-up': arrowUp,
	agent,
	board,
	check,
	clock,
	close,
	copy,
	cpu,
	download,
	github,
	hand,
	integration,
	key,
	loader,
	moon,
	more,
	plus,
	pr,
	project,
	settings,
	skill,
	sun,
	terminal,
	trash,
	logout,
	user,
	warning,
	zap
};

export type IconName = keyof typeof icons;
