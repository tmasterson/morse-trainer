"""This is a program to teach morse code.

by default it teaches at 20 wpm which is recommended.
It will run a group of symbols at a tim and test you on those symbols.
When it feels you have gotten all those symbols it tests you on that group plu
all previous groups.
"""


import curses
import logging
import random
from curses import wrapper
from time import sleep

import numpy as np

import sounddevice as sd


wpm = 20
morse_dict = {
        'E': '.',
        'I': '..',
        'T': '-',
        'S': '...',
        'A': '.-',
        'N': '-.',
        'H': '....',
        'U': '..-',
        'R': '.-.',
        'D': '-..',
        'M': '--',
        'W': '.--',
        'G': '--.',
        'V': '...-',
        'L': '.-..',
        'F': '..-.',
        'B': '-...',
        'K': '-.-',
        'O': '---',
        'P': '.--.',
        'X': '-..-',
        'C': '-.-.',
        'Z': '--..',
        'J': '.---',
        'Y': '-.--',
        'Q': '--.-',
        '0': '-----', '1': '.----', '2': '..---', '3': '...--',
        '4': '....-',
        '5': '.....', '6': '-....', '7': '--...', '8': '---..',
        '9': '----.',
        '.': '.-.-.-', ',': '--..--', '?': '..--..', "'": '.----.',
        '!': '-.-.--', '/': '-..-.', '(': '-.--.', ')': '-.--.-',
        '&': '.-...',
        ':': '---...', ';': '-.-.-.', '=': '-...-', '+': '.-.-.',
        '-': '-....-', '_': '..--.-', '"': '.-..-.', '$': '...-..-',
        '@': '.--.-.'
        }


def select_choice(choices, title):
    """Select one choice from an array of choices.

    Parameters:
    choices:  The array of choices from shich to choose one.
    title:  The title of the window.
    """
    # find length of longest choice
    max_length = len(title)
    for item in choices:
        if len(item) > max_length:
            max_length = len(item)
    # set up window for choices
    win = curses.newwin(len(choices)+2, max_length+2, 2, 2)
    win.border()
    # show window
    top = cur_line = 1
    bottom = top+len(choices)-1
    win.addstr(0, 1, title)
    for item in choices:
        win.addstr(cur_line, 1, item)
        cur_line += 1
    cur_line = top
    win.keypad(True)
    done = False
    while not done:
        win.move(cur_line, 1)
        win.refresh()
        ch = win.getch()
        if (ch == curses.KEY_DOWN):
            if (cur_line == bottom):
                cur_line = top
            else:
                cur_line += 1
        elif (ch == curses.KEY_UP):
            if (cur_line == top):
                cur_line = bottom
            else:
                cur_line -= 1
        elif (ch == 10):
            ch = win.instr(cur_line, 1).decode()
            done = True
    win.erase()
    win.refresh()
    del win
    return ch.split(':')[0]


def tone(duration, frequency=650, sampling_rate=44100):
    """Generate an audio wave object from a frequency and duration."""
    samples = np.sin(2*np.pi*np.arange(sampling_rate*duration)
                     * frequency/sampling_rate)
    samples *= 32767 / np.max(np.abs(samples))  # Normalize to 16 bit range
    samples = samples.astype(np.int16)
    sd.play(samples, samplerate=sampling_rate, blocking=True, device=12)
    return


def transmit(message):
    """Transmit/Play the message."""
    # time unit (secs)
    time_unit = 60/(50*wpm)

    dot_tone = time_unit
    dash_tone = 3 * time_unit
    char_wait = time_unit
    letter_wait = 3*time_unit
    word_wait = 7*time_unit
    message = message.upper()
    for c in message:
        if c == ' ':
            sleep(word_wait)
        else:
            for mark in morse_dict[c]:
                if mark == '.':
                    tone(dot_tone)
                elif mark == '-':
                    tone(dash_tone)
                sleep(char_wait)
            sleep(letter_wait)
    return


def generate_groups(group_length):
    """Generate groups of characters."""
    group_num = 1
    curr_group = 1
    groups = {}
    for k in morse_dict.keys():
        if group_num not in groups.keys():
            groups[group_num] = []
        if k not in groups.values():
            groups[group_num].append(k)
        curr_group += 1
        if curr_group > group_length:
            curr_group = 1
            group_num = group_num+1
    return groups


def learn_group():
    """Learn the selected froup."""
    group_length = 5
    groups = generate_groups(group_length)
    menu = []
    for k in groups.keys():
        menu.append(f'{k}: {groups[k]}')
    menu.append('Q: Quit')
    selection = select_choice(menu, 'Choose group to learn')
    if selection == 'Q':
        return
    group = []
    win = curses.newwin(7, curses.COLS-4, 2, 2)
    win.border()
    win.addstr(2, 2, 'Combine all previous groups Y/N: ')
    win.refresh()
    response = ''
    while response not in ['Y', 'N']:
        response = win.getch()
        response = chr(response).upper()
    if response == 'Y':
        for n in range(1, int(selection)+1):
            group += groups[n]
    else:
        group = groups[int(selection)]
    logging.info(f'The group is {group}')
    str = 'Press the character you hear or ctrl-X to end, ctrl-R to repeat. '
    win.addstr(3, 2, str)
    win.refresh()
    correct = {}
    for i in group:
        correct[i] = 0
    total_correct = 0  # the number of correct answers
    while (total_correct <= len(correct)*3):
        test_char = random.choice(group)
        done = False
        response = ''
        transmit(test_char)
        while (response != test_char):
            response = win.getch()
            if (response == 18):
                transmit(test_char)
                continue
            elif (response == 24):
                done = True
                break
            else:
                response = chr(response).upper()
            if (response == test_char):
                correct[test_char] += 1
                total_correct += 1
        if done:
            break
        if (correct[test_char] == 3):
            group.remove(test_char)
        if (not group):
            break
    win.clear()
    win.refresh()
    return


def code_test():
    """Test knowledge of code."""
    group_length = 5
    groups = generate_groups(group_length)
    menu = []
    for k in groups.keys():
        menu.append(f'{k}: {groups[k]}')
    menu.append('Q: Quit')
    selection = select_choice(menu, 'Choose group to learn')
    if selection == 'Q':
        return
    group = []
    win = curses.newwin(7, curses.COLS-4, 2, 2)
    win.border()
    win.addstr(2, 2, 'Combine all previous groups Y/N: ')
    win.refresh()
    for n in range(1, int(selection)+1):
        group += groups[n]
    logging.info(f'The group to be tested is {group}')
    str = 'Press the character you hear or ctrl-X to end. '
    win.addstr(3, 2, str)
    win.refresh()
    total_correct = 0  # the number of correct answers
    total_wrong = 0
    total = len(group)
    while (total_correct+total_wrong < total):
        test_char = random.choice(group)
        response = ''
        transmit(test_char)
        response = win.getch()
        if (response == 24):
            break
        else:
            response = chr(response).upper()
        if (response == test_char):
            total_correct += 1
        else:
            total_wrong += 1
        group.remove(test_char)
    win.addstr(4, 2, f'correct = {total_correct}, wrong = {total_wrong}.')
    response = win.getch()
    win.refresh()
    win.clear()
    win.refresh()
    return


def listen_to_qso(filename):
    """Listen to qso."""
    qso_list = []
    lines = ''
    with open(filename, 'r') as f:
        for line in f:
            if line.strip() == '':
                qso_list.append(lines)
                lines = ''
            else:
                lines = lines+line
    if lines != '':
        qso_list.append(lines)
    logging.info(f'There are {len(qso_list)} QSOs.')
    win = curses.newwin(curses.LINES-4, curses.COLS-4, 2, 2)
    win.border()
    response = ''
    win.addstr(2, 2, 'Press space to hear a QSO or Q to quit.')
    win.refresh()
    while response not in [' ', 'Q']:
        response = win.getch()
        response = chr(response).upper()
        if response == ' ':
            qso = random.choice(qso_list)
            logging.info(f'qso = {qso}')
            for line in qso.split('\n'):
                logging.info(f'{line}')
                transmit(line.strip())
                sleep(1)
            response = ''
    win.clear()
    win.refresh()
    return


def copy_qso(filename):
    """Practice copying a qso."""
    qso_list = []
    lines = ''
    with open(filename, 'r') as f:
        for line in f:
            if line.strip() == '':
                qso_list.append(lines)
                lines = ''
            else:
                lines = lines+line
    if lines != '':
        qso_list.append(lines)
    logging.info(f'There are {len(qso_list)} QSOs.')
    win = curses.newwin(curses.LINES-4, curses.COLS-4, 2, 2)
    win.border()
    response = ''
    win.addstr(2, 2, 'Press space to hear a QSO or Q to quit.')
    win.addstr(3, 2, 'Write each line as heard.')
    win.refresh()
    correct = wrong = 0
    while response not in [' ', 'Q']:
        response = win.getch()
        response = chr(response).upper()
        if response == ' ':
            qso = random.choice(qso_list)
            cur_line = 4
            for line in qso.split('\n'):
                transmit(line.strip())
                logging.info(line)
                s = win.getstr(cur_line, 2)
                logging.info(s)
                cur_line += 1
                if s == line:
                    correct += 1
                else:
                    wrong += 1
            response = ''
    win.clear()
    win.refresh()
    return


def main(stdscr):
    """Run main execution loops."""
    logging.basicConfig(filename='log.txt',
                        format='%(asctime)s:%(levelname)s %(message)s',
                        level=logging.DEBUG)
    stdscr.clear()
    stdscr.border()
    version = '0.0.1'
    title = f'Morse trainer version {version}'
    stdscr.addstr(0, int(curses.COLS/2)-int(len(title)/2), title)
    stdscr.refresh()
    menu = ['1:  Learn code.',
            '2:  Listen to qso.',
            '3: Test code knowledge.',
            '4: Copy QSO.',
            'Q: Quit.']
    response = ''
    while (response != 'Q'):
        response = select_choice(menu, 'Select menu option')
        if response == '2':
            listen_to_qso('morse-qso.txt')
        elif response == '1':
            learn_group()
        elif response == '3':
            code_test()
        elif response == 4:
            copy_qso('morse-qso.txt')
    return


if __name__ == '__main__':
    wrapper(main)
