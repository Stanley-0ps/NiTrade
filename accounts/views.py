from django.contrib.auth.decorators import login_required
from django.contrib import messages
from django.shortcuts import render, redirect

from businesses.models import Business
from .forms import CustomUserCreationForm

def register(request):
    if request.method == 'POST':
        form = CustomUserCreationForm(request.POST)

        if form.is_valid():
            user = form.save()

            messages.success(
                request,
                'Your NiTrade account has been created successfully!'
            )

            return redirect('login')
    else:
        form = CustomUserCreationForm()

    return render(
        request,
        'accounts/register.html',
        {'form': form}
    )


@login_required
def owner_dashboard(request):
    # Only business owners can access this dashboard.
    if request.user.role != 'business_owner':
        messages.error(
            request,
            'You do not have permission to access the business dashboard.'
        )
        return redirect('home')

    # Display only businesses belonging to this user.
    businesses = Business.objects.filter(
        owner=request.user
    ).select_related('category').order_by('-created_at')

    context = {
        'businesses': businesses,
        'business_count': businesses.count(),
    }

    return render(
        request,
        'accounts/owner_dashboard.html',
        context
    )
