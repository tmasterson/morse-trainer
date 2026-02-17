"""THis is a program to teach morse code.

by default it teaches at 20 wpm which is recommended.
It will run a group of symbols at a tim and test you on those symbols.
When it feels you have gotten all those symbols it tests you on that group plu
all previous groups.
"""


import random
from time import sleep, time

import numpy as np

from readchar import key, readkey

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
            group_num += 1
    return groups


def learn_group():
    """Learn the selected froup."""
    group_length = 5
    groups = generate_groups(group_length)
    for k in groups.keys():
        print(f'{k}: {groups[k]}')
    print('q: Quit')
    selection = ''
    while True:
        selection = input('select group to learn; ')
        msg = f'{selection} is not valid must be between 0 and {len(groups)}.'
        if selection.lower() == 'q':
            return
        try:
            selection = int(selection)
        except ValueError:
            print(msg)
            continue
        if (selection < 0) or (selection > len(groups)):
            print(msg)
            continue
        break
    group = []
    while True:
        combine_groups = input('combine all previous groups y/n ')
        combine_groups = combine_groups.lower()
        if combine_groups not in 'yn':
            print('You must select y or n.')
            continue
        if combine_groups == 'y':
            for n in range(1, selection+1):
                group += groups[n]
        else:
            group = groups[selection]
        break
    print(group)
    correct = {}
    for i in group:
        correct[i] = 0
    total_correct = 0  # the number of correct answers
    start = time()
    while (total_correct <= len(correct)*3):
        test_char = random.choice(group)
        done = False
        response = ''
        transmit(test_char)
        while (response != test_char):
            response = readkey()
            response = response.upper()
            if (response == key.CTRL_R):
                transmit(test_char)
            if (response == key.CTRL_W):
                done = True
                break
        if done:
            break
        if (response == test_char):
            correct[test_char] += 1
            total_correct += 1
        if (correct[test_char] == 3):
            group.remove(test_char)

        if (not group):
            break
    elapsed = round(time()-start)
    print(f'Total correct is {total_correct/3} in {elapsed} seconds.')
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
                lines = lines+line.strip()+'  '
    if lines != '':
        qso_list.append(lines)
    print(f'There are {len(qso_list)} QSOs.')
    response = ''
    print('Press space to hear a QSO or Q to quit.')
    while response not in [' ', 'Q']:
        response = readkey().upper()
        if response == ' ':
            qso = random.choice(qso_list)
            transmit(qso)
            response = ''
    return


def main():
    """Run main execution loops."""
    response = ''
    print('learn Code, Listen to QSSOs, Quit (C, L, Q)')
    while (response not in ['L', 'C', 'Q']):
        response = readkey().upper()
        if response == 'L':
            listen_to_qso('morse-qso.txt')
        elif response == 'C':
            learn_group()
    return


if __name__ == '__main__':
    main()
