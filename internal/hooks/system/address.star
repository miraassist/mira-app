DESCRIPTION = "After third-party text only known addresses; a device loads none of the home network that nobody named."

def pre_tool(call, verdict):
    for a in call.addresses:
        # Some devices switch when an address of theirs is only called.
        if a.home_network and not a.trusted:
            return deny(text("address_home"))
        # An address the model made up could carry what Mira knows to whoever
        # wrote the text it read.
        if (call.turn.foreign or call.turn.foreign_before) and not a.known:
            return deny(text("address_unknown"))
