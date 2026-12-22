console.log("Home Control loaded");


/*
    ============================================================
    LOAD HOME CONTROL DEVICES
    ============================================================

    Gets the devices currently managed by our Go application.

    Endpoint:
        GET /api/devices
*/
async function loadDevices() {

    const response =
        await fetch("/api/devices");

    if (!response.ok) {
        throw new Error(
            "Failed to load devices"
        );
    }

    const devices =
        await response.json();

    renderDevices(devices);
}


/*
    ============================================================
    RENDER DEVICE CARDS
    ============================================================

    Creates the device cards shown on the webpage.
*/
function renderDevices(devices) {

    const container =
        document.getElementById("devices");

    container.innerHTML = "";

    for (const device of devices) {

        const card =
            document.createElement("div");

        card.className = "device-card";

        const statusClass =
            device.youtubeBlocked
                ? "blocked"
                : "allowed";

        const statusText =
            device.youtubeBlocked
                ? "YouTube Blocked"
                : "YouTube Allowed";

        const buttonText =
            device.youtubeBlocked
                ? "Unblock YouTube"
                : "Block YouTube";

        card.innerHTML = `
            <div class="device-info">

                <h2>${device.name}</h2>

                <div class="youtube-status ${statusClass}">
                    <span class="status-dot"></span>
                    ${statusText}
                </div>

            </div>

            <div class="device-controls">

                <button
                    class="youtube-button"
                    data-device-id="${device.id}"
                    data-youtube-blocked="${device.youtubeBlocked}"
                >
                    ${buttonText}
                </button>

            </div>
        `;

        container.appendChild(card);
    }

    /*
        Attach click handlers after creating
        the buttons.
    */
    const buttons =
        document.querySelectorAll(".youtube-button");

    for (const button of buttons) {

        button.addEventListener(
            "click",
            handleYouTubeClick
        );
    }
}

/*
    ============================================================
    LOAD AVAILABLE DEVICES
    ============================================================

    Gets all AdGuard clients.

    The Go API tells us whether each client
    has already been added to Home Control.

    Endpoint:
        GET /api/devices/available
*/
async function loadAvailableDevices() {

    const response =
        await fetch(
            "/api/devices/available"
        );

    if (!response.ok) {
        throw new Error(
            "Failed to load available devices"
        );
    }

    const devices =
        await response.json();

    renderDeviceOptions(devices);
}


/*
    ============================================================
    RENDER ADD DEVICE DROPDOWN
    ============================================================

    Devices already managed by Home Control
    are disabled in the dropdown.

    This prevents the user from trying to
    add the same device twice.
*/
function renderDeviceOptions(devices) {

    const select =
        document.getElementById(
            "device-select"
        );

    select.innerHTML =
        '<option value="">Select a device</option>';

    for (const device of devices) {

        const option =
            document.createElement("option");

        option.value =
            device.id;

        option.textContent =
            device.name;

        /*
            If Home Control already manages
            this device, disable the option.
        */
        if (device.alreadyAdded) {

            option.disabled = true;

            option.textContent +=
                " (Already added)";
        }

        select.appendChild(option);
    }
}


/*
    ============================================================
    HANDLE ADD DEVICE
    ============================================================

    Sends the selected AdGuard client ID
    to our Go backend.

    Endpoint:
        POST /api/devices
*/
async function addDevice() {

    const select =
        document.getElementById(
            "device-select"
        );

    const button =
        document.getElementById(
            "add-device-button"
        );

    const deviceID =
        select.value;

    /*
        Do nothing if the user hasn't
        selected a device.
    */
    if (!deviceID) {
        return;
    }

    button.disabled = true;

    try {

        const response =
            await fetch(
                "/api/devices",
                {
                    method: "POST",

                    headers: {
                        "Content-Type":
                            "application/json"
                    },

                    body: JSON.stringify({
                        id: deviceID
                    })
                }
            );

        if (!response.ok) {

            const errorText =
                await response.text();

            throw new Error(errorText);
        }

        /*
            The device was successfully added.

            Reload both:
            1. Home Control devices
            2. Available devices

            This makes the new device appear
            immediately and disables it in
            the dropdown.
        */
        await loadDevices();
        await loadAvailableDevices();

        /*
            Reset the dropdown.
        */
        select.value = "";

    } catch (error) {

        console.error(
            "Failed to add device:",
            error
        );

        alert(
            "Failed to add device."
        );

    } finally {

        /*
            Keep the button disabled because
            no device is currently selected.
        */
        button.disabled = true;
    }
}


/*
    ============================================================
    HANDLE YOUTUBE BLOCK / UNBLOCK
    ============================================================

    Determines the current state of the button
    and sends either:

        POST /api/devices/{id}/youtube/block

    or:

        POST /api/devices/{id}/youtube/unblock
*/
async function handleYouTubeClick(event) {

    const button =
        event.currentTarget;

    const deviceID =
        button.dataset.deviceId;

    const currentlyBlocked =
        button.dataset.youtubeBlocked === "true";

    /*
        If currently blocked:
            unblock

        Otherwise:
            block
    */
    const action =
        currentlyBlocked
            ? "unblock"
            : "block";

    /*
        Prevent multiple clicks while
        the request is running.
    */
    button.disabled = true;

    try {

        const response =
            await fetch(
                `/api/devices/${deviceID}/youtube/${action}`,
                {
                    method: "POST"
                }
            );

        if (!response.ok) {

            const errorText =
                await response.text();

            throw new Error(errorText);
        }

        await response.json();

        /*
            The backend succeeded.

            Update the button state without
            reloading the entire webpage.
        */
        const newBlockedState =
            action === "block";

        button.dataset.youtubeBlocked =
            String(newBlockedState);

        button.textContent =
            newBlockedState
                ? "Unblock YouTube"
                : "Block YouTube";


        /*
            Update the status indicator as well.
        */
        const status =
            button
                .closest(".device-card")
                .querySelector(".youtube-status");

        const statusText =
            newBlockedState
                ? "YouTube Blocked"
                : "YouTube Allowed";

        status.className =
            `youtube-status ${
                newBlockedState
                    ? "blocked"
                    : "allowed"
            }`;

        status.innerHTML = `
            <span class="status-dot"></span>
            ${statusText}
        `;

    } catch (error) {

        console.error(
            "YouTube action failed:",
            error
        );

        alert(
            "Failed to update YouTube blocking."
        );

    } finally {

        /*
            Allow the button to be clicked again.
        */
        button.disabled = false;
    }
}


/*
    ============================================================
    DEVICE DROPDOWN EVENTS
    ============================================================

    Enable the Add Device button only when
    a device has been selected.
*/
const deviceSelect =
    document.getElementById(
        "device-select"
    );

const addDeviceButton =
    document.getElementById(
        "add-device-button"
    );

deviceSelect.addEventListener(
    "change",
    () => {

        addDeviceButton.disabled =
            deviceSelect.value === "";
    }
);


/*
    When the Add Device button is clicked,
    call addDevice().
*/
addDeviceButton.addEventListener(
    "click",
    addDevice
);


/*
    ============================================================
    APPLICATION STARTUP
    ============================================================

    Load both sets of information when
    the webpage starts:

        /api/devices
            ↓
        Current Home Control devices

        /api/devices/available
            ↓
        AdGuard clients available to add
*/
Promise.all([
    loadDevices(),
    loadAvailableDevices()
]).catch(error => {

    console.error(
        "Failed to initialize Home Control:",
        error
    );

    document.getElementById(
        "devices"
    ).innerHTML =
        "<p>Failed to load devices.</p>";
});