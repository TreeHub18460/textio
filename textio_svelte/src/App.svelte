<script lang="ts">
    //    import Counter from "./lib/Counter.svelte";

    let g = "";

    function send() {
        let name = prompt("what is your name");
        let msgSent = prompt("what will you send");
        fetch(
            "http://localhost:2010/send?msg=" + msgSent + "&sender=" + name,
        ).catch((error) => console.error(error));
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

<h1>{g}</h1>
<button on:click={fetching}>refresh</button>
<button on:click={send}>send msg</button>
