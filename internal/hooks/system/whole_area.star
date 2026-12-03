DESCRIPTION = "Never switch a whole room or floor without naming what."

# Switching with only an area or a floor turns on (or off) everything there:
# lights, shutters, heating, the TV (docs/spec/hooks.md, The built-in hooks).
TOOLS = ["HassTurnOn", "HassTurnOff"]

def pre_tool(call, verdict):
    if call.tool.server != "ha" or call.tool.name.split("__")[-1] not in TOOLS:
        return None
    a = call.args
    if (a.get("area") or a.get("floor")) and not (a.get("name") or a.get("domain") or a.get("device_class")):
        return deny(text("whole_area"))
