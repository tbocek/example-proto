using System.Net;
using System.Net.Sockets;

class UdpListener
{
    static void Main()
    {
        Console.WriteLine("listening...");

        IPEndPoint localEP = new IPEndPoint(IPAddress.Any, 7000);
        using var udp = new UdpClient(localEP);

        byte[] b = udp.Receive(ref localEP);

        uint value = (uint)((b[0] << 24) | (b[1] << 16) | (b[2] << 8) | b[3]);

        Console.WriteLine($"Received {b.Length} bytes, decoded: {value}");
    }
}
