<script lang="ts">
    let g = "";
    //const nameButton = document.getElementById("name")
    //const msgButton = document.getElementById("msg")
    let name = ""
    let msgSent = ""

    function send() {
        //let name = prompt("what is your name");
        //let msgSent = prompt("what will you send");
        fetch(
            "http://localhost:2010/send?msg=" + msgSent+ "&sender=" + name,
        ).catch((error) => console.error(error));
        fetching()
    }

    function fetching() {
        fetch("http://localhost:2010/view")
            .then((response) => {
                return response.text();
            })
            .then((actualData) => {
                //alert(actualData);
                g = actualData;
            })
            .catch((error) => console.error(error));
    }

    fetching();
</script>

<div class="msg">{g}</div>
<button on:click={fetching}>refresh</button>
<button on:click={send}>send msg</button>
<p>name</p>
<input id="name" type="text" bind:value={name}>
<p>msg</p>
<input id="msg" type="text" bind:value={msgSent} >
