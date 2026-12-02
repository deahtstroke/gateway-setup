docker run --name ephemeral-2 -d \
	-v ephemeral-2:/usr/loca/bin/ignition/data \
	-p 9092:8088 -p 9046:8043 \
	-u root --network gateway-setups_ignition_network \
	inductiveautomation/ignition:8.1.44 \
	-n gatewayD -a localhost -h 9091 -s 9045 -n ephemeral-2
