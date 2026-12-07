# QUO

A CLI Browser

## USAGE

- To operate it type the command id/index.
- To search type the `6` command and press enter.
  - Now, search for the page that you are looking for and press "Enter".
  - To run the page, type `-y {id}` the id is the page id/index as shown in the CLI.
  - To close the search query command type `-n`.
- To close the browser type `0`.

## Concepts

### Browser
<<<<<<< Updated upstream
- Shutdown channel is the global channel that shutsdown all the tab. The command channel is local channel that only has access to a particular tab
=======

- Running in the main thread
- Shutdown channel is the global channel that shutsdown all the tab. It closes all the hosts first and then simply set the tabs to nil.
>>>>>>> Stashed changes

### User Input

- It is running in an individual Goroutine. (parent: main)

### Tabs

- The command channel is local channel that only has access to a particular tab.
- New tab is like creating new Goroutine. (parent: user_input)
- 1 Tab can only serve 1 webpage at a time.
- The server that serves the webpage runs in a goroutine. (parent: tab)

### Webpage

- A webpage is simply a static HTML/CSS/JS directory.
- All the webpages are read from the `/webpages` directory.
- Two way to _remove_ or _add_ a new webpage to the browser:
  - You can paste the directory that contains the necessary files inside the `/webpages`.
  - Use the `Search` option and try searching for the particular webpage.

### Search

- User can search the local webpages and the webpages of the nodes

### Synchronization

- It is running in an individual Goroutine. (parent: main)
- If another browser sends a message starting with "1" then that means they are checking if you are active and interested in sending the nodes copy you have
- If the message starts with "n" then it is the list of nodes, ip:port,ip:port...
- 0 has no use at the moment.

### Settings
<<<<<<< Updated upstream
- Receiver: if this is off then the browser works offline only. It cannot sync or search external webpages.
- Allow Sync: if this is off, then even if the receiver is enabled, no will be able to get the copy of your nodes.
=======

- Sync: if this is off, then the browser is completely disconnected from nodes.
- SendNodes: if this is off, then the browser never shares its nodes.
- ReceiveNodes: if this is off then the browser never saves any received nodes.
>>>>>>> Stashed changes

## TO-DO

- Implement QUIC
- Clean variables like `Webpages` after user goes back to main user input.
- anyone can send nodes, without limit. add some rate limit to receiving nodes and the receivers.
