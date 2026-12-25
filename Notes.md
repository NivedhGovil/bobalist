## TUIs 
TUIs are applications which execute in the terminal, having all sorts of UI elements like inputs, menus, views etc. and perform all kinds of complex functions. 

## Elm Architecture
The App produces the view that will be displayed. The Display, in-turn, sends any updates in the form of messages, back to the App, which makes the App update the View as required.

It can be broken down into three parts.

MODEL: The current state of the application.
VIEW: A method to turn the Model (the state of the App) into the display, that will be shown
UPDATE: A method to receive the messages from the View and update the Model as required.

